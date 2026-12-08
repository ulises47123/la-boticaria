package medios

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
)

// fragmento es un chunk RIFF de un WebP: su nombre de 4 letras y sus datos (sin el relleno final).
type fragmento struct {
	id    string
	datos []byte
}

// leerFragmentos separa los chunks de un WebP. Falla si no es RIFF/WEBP o si un chunk se corta.
func leerFragmentos(w []byte) ([]fragmento, error) {
	if len(w) < 12 || string(w[0:4]) != "RIFF" || string(w[8:12]) != "WEBP" {
		return nil, errors.New("no es un WebP")
	}
	return leerChunks(w[12:])
}

// leerChunks separa una secuencia de chunks (sin la cabecera RIFF).
func leerChunks(w []byte) ([]fragmento, error) {
	var fr []fragmento
	for i := 0; i+8 <= len(w); {
		n := int(binary.LittleEndian.Uint32(w[i+4 : i+8]))
		fin := i + 8 + n
		if fin > len(w) {
			return nil, errors.New("WebP cortado: un chunk pasa del final del archivo")
		}
		fr = append(fr, fragmento{id: string(w[i : i+4]), datos: w[i+8 : fin]})
		i = fin + n%2 // los chunks van alineados a 2 bytes
	}
	return fr, nil
}

// primerCuadro arma un webp fijo con el primer cuadro de un webp animado (chunk ANMF). Hace falta
// porque la build de ffmpeg que usa el bot no lee webp animados: el cuadro se le da como imagen fija.
func primerCuadro(w []byte) ([]byte, error) {
	fr, err := leerFragmentos(w)
	if err != nil {
		return nil, err
	}
	for _, f := range fr {
		if f.id != "ANMF" {
			continue
		}
		// cabecera del ANMF: X/2, Y/2, ancho-1, alto-1 (3 bytes cada uno), duración (3) y flags (1)
		if len(f.datos) < 16 {
			return nil, errors.New("cuadro ANMF demasiado corto")
		}
		ancho := int(uint32(f.datos[6])|uint32(f.datos[7])<<8|uint32(f.datos[8])<<16) + 1
		alto := int(uint32(f.datos[9])|uint32(f.datos[10])<<8|uint32(f.datos[11])<<16) + 1
		sub, err := leerChunks(f.datos[16:])
		if err != nil {
			return nil, err
		}
		alfa := false
		for _, s := range sub {
			if s.id == "ALPH" {
				alfa = true
			}
			if s.id == "VP8L" {
				_, _, a, err := dimensionesVP8(s)
				if err != nil {
					return nil, err
				}
				alfa = alfa || a
			}
		}
		v := make([]byte, 10)
		if alfa {
			v[0] = 0x10 // bit ALPHA
		}
		ponerUint24(v[4:7], ancho-1)
		ponerUint24(v[7:10], alto-1)
		return armarWebp(append([]fragmento{{id: "VP8X", datos: v}}, sub...)), nil
	}
	return nil, errors.New("el webp animado no tiene cuadros")
}

// armarWebp arma el contenedor RIFF/WEBP con los chunks dados, rellenando cada uno a longitud par.
func armarWebp(fr []fragmento) []byte {
	cuerpo := []byte("WEBP")
	for _, f := range fr {
		cuerpo = append(cuerpo, f.id...)
		cuerpo = binary.LittleEndian.AppendUint32(cuerpo, uint32(len(f.datos)))
		cuerpo = append(cuerpo, f.datos...)
		if len(f.datos)%2 == 1 {
			cuerpo = append(cuerpo, 0)
		}
	}
	out := append([]byte("RIFF"), binary.LittleEndian.AppendUint32(nil, uint32(len(cuerpo)))...)
	return append(out, cuerpo...)
}

// dimensionesVP8 saca el ancho y el alto reales de un chunk VP8 (lossy) o VP8L (lossless).
// alfa indica si el VP8L dice que usa transparencia (los VP8 sueltos no tienen alfa).
func dimensionesVP8(f fragmento) (ancho, alto int, alfa bool, err error) {
	d := f.datos
	switch f.id {
	case "VP8 ":
		if len(d) < 10 || !bytes.Equal(d[3:6], []byte{0x9d, 0x01, 0x2a}) {
			return 0, 0, false, errors.New("cabecera VP8 inválida")
		}
		ancho = int(binary.LittleEndian.Uint16(d[6:8]) & 0x3fff)
		alto = int(binary.LittleEndian.Uint16(d[8:10]) & 0x3fff)
		return ancho, alto, false, nil
	case "VP8L":
		if len(d) < 5 || d[0] != 0x2f {
			return 0, 0, false, errors.New("cabecera VP8L inválida")
		}
		v := binary.LittleEndian.Uint32(d[1:5])
		return int(v&0x3fff) + 1, int((v>>14)&0x3fff) + 1, (v>>28)&1 == 1, nil
	}
	return 0, 0, false, fmt.Errorf("chunk %q no es de imagen", f.id)
}

// DimensionesWebP devuelve el ancho y el alto reales de un WebP (fijo o animado). Mira primero el
// lienzo del chunk VP8X; si no lo hay, el chunk VP8/VP8L, o la cabecera del primer cuadro ANMF.
func DimensionesWebP(w []byte) (ancho, alto int, err error) {
	fr, err := leerFragmentos(w)
	if err != nil {
		return 0, 0, err
	}
	for _, f := range fr {
		if f.id == "VP8X" {
			if len(f.datos) < 10 {
				return 0, 0, errors.New("chunk VP8X demasiado corto")
			}
			ancho = int(uint32(f.datos[4])|uint32(f.datos[5])<<8|uint32(f.datos[6])<<16) + 1
			alto = int(uint32(f.datos[7])|uint32(f.datos[8])<<8|uint32(f.datos[9])<<16) + 1
			return ancho, alto, nil
		}
	}
	for _, f := range fr {
		switch f.id {
		case "VP8 ", "VP8L":
			ancho, alto, _, err = dimensionesVP8(f)
			return ancho, alto, err
		case "ANMF":
			if len(f.datos) < 12 {
				return 0, 0, errors.New("cuadro ANMF demasiado corto")
			}
			ancho = int(uint32(f.datos[6])|uint32(f.datos[7])<<8|uint32(f.datos[8])<<16) + 1
			alto = int(uint32(f.datos[9])|uint32(f.datos[10])<<8|uint32(f.datos[11])<<16) + 1
			return ancho, alto, nil
		}
	}
	return 0, 0, errors.New("el WebP no tiene datos de imagen")
}

// ponerEXIF deja el chunk EXIF al final del WebP. Si el archivo es "simple" (solo VP8 o VP8L), lo
// pasa a formato extendido con un chunk VP8X. Si ya es extendido, activa el bit EXIF.
func ponerEXIF(w, exif []byte) ([]byte, error) {
	fr, err := leerFragmentos(w)
	if err != nil {
		return nil, err
	}
	var nuevos []fragmento
	for _, f := range fr {
		if f.id != "EXIF" { // se reemplaza el que hubiera
			nuevos = append(nuevos, f)
		}
	}
	idx := -1
	for i, f := range nuevos {
		if f.id == "VP8X" {
			idx = i
		}
	}
	if idx >= 0 {
		if len(nuevos[idx].datos) < 10 {
			return nil, errors.New("chunk VP8X demasiado corto")
		}
		v := append([]byte(nil), nuevos[idx].datos...) // copia: no se toca el archivo original
		v[0] |= 0x08                                   // bit EXIF
		nuevos[idx].datos = v
	} else {
		imagen := -1
		for i, f := range nuevos {
			if f.id == "VP8 " || f.id == "VP8L" {
				imagen = i
				break
			}
		}
		if imagen < 0 {
			return nil, errors.New("el WebP no tiene datos de imagen VP8 ni VP8L")
		}
		ancho, alto, alfa, err := dimensionesVP8(nuevos[imagen])
		if err != nil {
			return nil, err
		}
		v := make([]byte, 10)
		v[0] = 0x08 // bit EXIF
		if alfa {
			v[0] |= 0x10 // bit ALPHA
		}
		ponerUint24(v[4:7], ancho-1)
		ponerUint24(v[7:10], alto-1)
		nuevos = append([]fragmento{{id: "VP8X", datos: v}}, nuevos...)
	}
	nuevos = append(nuevos, fragmento{id: "EXIF", datos: exif})
	return armarWebp(nuevos), nil
}

func ponerUint24(b []byte, x int) {
	b[0], b[1], b[2] = byte(x), byte(x>>8), byte(x>>16)
}

// tieneAnimacion dice si el WebP tiene chunks ANIM o ANMF (solo los animados los tienen).
func tieneAnimacion(w []byte) (bool, error) {
	fr, err := leerFragmentos(w)
	if err != nil {
		return false, err
	}
	for _, f := range fr {
		if f.id == "ANIM" || f.id == "ANMF" {
			return true, nil
		}
	}
	return false, nil
}

// leerEXIF saca el contenido del chunk EXIF de un WebP (para comprobar los metadatos).
func leerEXIF(w []byte) ([]byte, error) {
	fr, err := leerFragmentos(w)
	if err != nil {
		return nil, err
	}
	for _, f := range fr {
		if f.id == "EXIF" {
			return f.datos, nil
		}
	}
	return nil, errors.New("el WebP no tiene chunk EXIF")
}

// metadatosPaquete es el JSON que WhatsApp lee del EXIF para mostrar el nombre del paquete.
// sound-sha256 solo va en los stickers con sonido (igual que en sticker.js).
type metadatosPaquete struct {
	ID     string   `json:"sticker-pack-id"`
	Nombre string   `json:"sticker-pack-name"`
	Autor  string   `json:"sticker-pack-publisher"`
	Emojis []string `json:"emojis"`
	Sonido string   `json:"sound-sha256,omitempty"`
}

// uuidV4 genera un UUID versión 4 aleatorio.
func uuidV4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// conMetadatos agrega el EXIF con el nombre del paquete y el autor. soundSHA es el sha256 en base64
// del audio del sticker con sonido ( si no tiene).
func (h *Herramientas) conMetadatos(webp []byte, soundSHA string) ([]byte, error) {
	id, err := uuidV4()
	if err != nil {
		return nil, fmt.Errorf("no se pudo generar el id del paquete: %w", err)
	}
	nombre, autor := h.paquete()
	var cuerpo bytes.Buffer
	enc := json.NewEncoder(&cuerpo)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(metadatosPaquete{ID: id, Nombre: nombre, Autor: autor, Emojis: []string{}, Sonido: soundSHA}); err != nil {
		return nil, err
	}
	datosJSON := bytes.TrimSuffix(cuerpo.Bytes(), []byte("\n"))
	// cabecera TIFF de 22 bytes, igual que en sticker.js; el largo del JSON va en el byte 14
	cabecera := []byte{
		0x49, 0x49, 0x2a, 0x00, 0x08, 0x00, 0x00, 0x00, 0x01, 0x00, 0x41, 0x57, 0x07, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x16, 0x00, 0x00, 0x00,
	}
	binary.LittleEndian.PutUint32(cabecera[14:18], uint32(len(datosJSON)))
	exif := append(cabecera, datosJSON...)
	return ponerEXIF(webp, exif)
}

// duracionWebp suma la duración de los cuadros de un webp animado (chunks ANMF), en segundos.
func duracionWebp(w []byte) (float64, error) {
	fr, err := leerFragmentos(w)
	if err != nil {
		return 0, err
	}
	ms := 0
	for _, f := range fr {
		if f.id == "ANMF" && len(f.datos) >= 15 {
			ms += int(uint32(f.datos[12]) | uint32(f.datos[13])<<8 | uint32(f.datos[14])<<16)
		}
	}
	return float64(ms) / 1000, nil
}
