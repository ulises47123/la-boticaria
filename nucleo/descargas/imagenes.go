package descargas

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"image"
	_ "image/gif"  // GIF: dimensiones y cuadros
	_ "image/jpeg" // JPEG: dimensiones
	"io"
	"log"
	"os"
	"path/filepath"
)

// Fotos de Contenido (PLANES.md): se lee el encabezado de cada imagen para saber si tiene transparencia o es
// animada (sticker), y se reconvierte a JPEG si pesa mucho o tiene un lado muy grande.

const (
	topeFotoBytes     = 5 * megaByte // por encima, se reconvierte
	ladoMaximoFoto    = 4096         // lado mayor por encima del cual se reconvierte
	ladoReconvertida  = 2560         // lado mayor de la foto reconvertida
	flagWebPAlfa      = 0x10         // VP8X: bit de alfa
	flagWebPAnimacion = 0x02         // VP8X: bit de animación
)

var (
	firmaPNG  = []byte("\x89PNG\r\n\x1a\n")
	firmaJPEG = []byte{0xff, 0xd8, 0xff}
)

// infoImagen es lo que se saca del encabezado de una imagen.
type infoImagen struct {
	Mimetype    string
	Ancho, Alto int
	Alfa        bool // transparencia (PNG con canal alfa o tRNS; WebP con alfa). GIF no tiene alfa aquí.
	Animada     bool // GIF con más de un cuadro o WebP con bandera de animación
}

// analizarImagen detecta el formato por la firma y lee dimensiones, alfa y animación sin decodificar los píxeles.
func analizarImagen(datos []byte) (infoImagen, error) {
	switch {
	case bytes.HasPrefix(datos, firmaPNG):
		return analizarPNG(datos)
	case len(datos) >= 12 && string(datos[:4]) == "RIFF" && string(datos[8:12]) == "WEBP":
		return analizarWebP(datos)
	}
	cfg, formato, err := image.DecodeConfig(bytes.NewReader(datos))
	if err != nil {
		return infoImagen{}, fmt.Errorf("no es una imagen conocida: %w", err)
	}
	info := infoImagen{Ancho: cfg.Width, Alto: cfg.Height}
	switch formato {
	case "jpeg":
		info.Mimetype = "image/jpeg"
	case "gif":
		info.Mimetype = "image/gif"
		info.Animada = contarCuadrosGIF(datos) > 1
	default:
		return infoImagen{}, fmt.Errorf("formato %s no soportado", formato)
	}
	return info, nil
}

// analizarPNG lee IHDR (dimensiones y tipo de color) y busca el chunk tRNS, que también es transparencia.
func analizarPNG(datos []byte) (infoImagen, error) {
	info := infoImagen{Mimetype: "image/png"}
	visto := false
	p := len(firmaPNG)
	for p+8 <= len(datos) {
		n := int(binary.BigEndian.Uint32(datos[p : p+4]))
		tipo := string(datos[p+4 : p+8])
		cuerpo := p + 8
		switch tipo {
		case "IHDR":
			if cuerpo+10 > len(datos) {
				return infoImagen{}, fmt.Errorf("PNG con IHDR cortado")
			}
			info.Ancho = int(binary.BigEndian.Uint32(datos[cuerpo : cuerpo+4]))
			info.Alto = int(binary.BigEndian.Uint32(datos[cuerpo+4 : cuerpo+8]))
			tipoColor := datos[cuerpo+9]
			info.Alfa = tipoColor == 4 || tipoColor == 6
			visto = true
		case "tRNS":
			info.Alfa = true
		case "IDAT", "IEND":
			// tRNS va antes de IDAT: con los datos de imagen ya no hace falta seguir
			return cerrarPNG(info, visto)
		}
		p = cuerpo + n + 4 // datos y CRC
	}
	return cerrarPNG(info, visto)
}

func cerrarPNG(info infoImagen, visto bool) (infoImagen, error) {
	if !visto || info.Ancho == 0 || info.Alto == 0 {
		return infoImagen{}, fmt.Errorf("PNG sin encabezado válido")
	}
	return info, nil
}

// analizarWebP recorre los chunks RIFF: VP8X (alfa, animación, tamaño del lienzo), VP8L (alfa y tamaño)
// o VP8 (tamaño).
func analizarWebP(datos []byte) (infoImagen, error) {
	info := infoImagen{Mimetype: "image/webp"}
	p := 12
	for p+8 <= len(datos) {
		tipo := string(datos[p : p+4])
		n := int(binary.LittleEndian.Uint32(datos[p+4 : p+8]))
		cuerpo := p + 8
		fin := min(cuerpo+n, len(datos))
		carga := datos[cuerpo:fin]
		switch tipo {
		case "VP8X":
			if len(carga) >= 10 {
				info.Alfa = carga[0]&flagWebPAlfa != 0
				info.Animada = info.Animada || carga[0]&flagWebPAnimacion != 0
				info.Ancho = 1 + le24(carga[4:7])
				info.Alto = 1 + le24(carga[7:10])
			}
		case "VP8L":
			if len(carga) >= 5 && carga[0] == 0x2f {
				v := binary.LittleEndian.Uint32(carga[1:5])
				info.Ancho = int(v&0x3fff) + 1
				info.Alto = int((v>>14)&0x3fff) + 1
				info.Alfa = (v>>28)&1 == 1
			}
		case "VP8 ":
			if len(carga) >= 10 && carga[3] == 0x9d && carga[4] == 0x01 && carga[5] == 0x2a {
				info.Ancho = int(binary.LittleEndian.Uint16(carga[6:8]) & 0x3fff)
				info.Alto = int(binary.LittleEndian.Uint16(carga[8:10]) & 0x3fff)
			}
		case "ANMF":
			info.Animada = true
		}
		p = cuerpo + n + n%2 // los chunks van con relleno a par
	}
	if info.Ancho == 0 || info.Alto == 0 {
		return infoImagen{}, fmt.Errorf("WebP sin encabezado válido")
	}
	return info, nil
}

func le24(b []byte) int {
	return int(b[0]) | int(b[1])<<8 | int(b[2])<<16
}

// contarCuadrosGIF cuenta las imágenes del GIF. Se para en 2: con eso alcanza para saber si es animado.
func contarCuadrosGIF(datos []byte) int {
	if len(datos) < 13 {
		return 0
	}
	p := 13 // firma (6) y descriptor de pantalla lógica (7)
	if datos[10]&0x80 != 0 {
		p += 3 * (1 << ((datos[10] & 7) + 1)) // tabla de colores global
	}
	cuadros := 0
	for p < len(datos) {
		switch datos[p] {
		case 0x3b: // fin
			return cuadros
		case 0x21: // extensión: etiqueta y subbloques
			p = saltarSubbloques(datos, p+2)
		case 0x2c: // imagen
			cuadros++
			if cuadros > 1 || p+10 > len(datos) {
				return cuadros
			}
			marca := datos[p+9]
			p += 10
			if marca&0x80 != 0 {
				p += 3 * (1 << ((marca & 7) + 1)) // tabla de colores local
			}
			p = saltarSubbloques(datos, p+1) // +1: tamaño mínimo del código LZW
		default:
			return cuadros
		}
	}
	return cuadros
}

// saltarSubbloques avanza por los subbloques (tamaño + datos) hasta el bloque de tamaño 0.
func saltarSubbloques(datos []byte, p int) int {
	for p < len(datos) {
		n := int(datos[p])
		p++
		if n == 0 {
			return p
		}
		p += n
	}
	return p
}

// esImagenArchivo mira la firma del archivo (sin leerlo entero, para que un video grande no pese en memoria).
func esImagenArchivo(ruta string) bool {
	f, err := os.Open(ruta)
	if err != nil {
		return false
	}
	defer f.Close()
	cab := make([]byte, 12)
	n, _ := io.ReadFull(f, cab)
	cab = cab[:n]
	return bytes.HasPrefix(cab, firmaPNG) || bytes.HasPrefix(cab, firmaJPEG) || bytes.HasPrefix(cab, []byte("GIF8")) ||
		(len(cab) == 12 && string(cab[:4]) == "RIFF" && string(cab[8:]) == "WEBP")
}

// necesitaReconvertir dice si una foto pesa o mide más de lo que conviene mandar.
func necesitaReconvertir(tamano int64, ancho, alto int) bool {
	return tamano > topeFotoBytes || max(ancho, alto) > ladoMaximoFoto
}

// argsReconvertirFoto pasa la foto a JPEG con el lado mayor en ladoReconvertida (sin agrandar).
func argsReconvertirFoto(origen, salida string) []string {
	return []string{
		"-i", origen,
		"-vf", fmt.Sprintf(`scale=min(%d\,iw):min(%d\,ih):force_original_aspect_ratio=decrease`, ladoReconvertida, ladoReconvertida),
		"-frames:v", "1", "-q:v", "2", salida,
	}
}

// fotosDe arma las fotos con su formato y su marca de sticker. Primero descarta lo que no es imagen y después
// aplica el tope de FotosMaximas; las que sobran se cuentan en omitidas.
func (d *Descargador) fotosDe(ctx context.Context, dir string, rutas []string, em *emisor) ([]Foto, int, error) {
	var validas []string
	for _, ruta := range rutas {
		if esImagenArchivo(ruta) {
			validas = append(validas, ruta)
		}
	}
	omitidas := 0
	if len(validas) > FotosMaximas {
		omitidas = len(validas) - FotosMaximas
		validas = validas[:FotosMaximas]
	}
	var fotos []Foto
	for i, ruta := range validas {
		f, err := d.fotoDe(ctx, dir, ruta, i, em)
		if err != nil {
			if ctx.Err() != nil {
				return nil, 0, ctx.Err()
			}
			continue
		}
		fotos = append(fotos, f)
	}
	if len(fotos) == 0 {
		return nil, 0, ErrorUsuario{Texto: textoGenerico, Detalle: "ninguna de las imágenes se pudo leer"}
	}
	return fotos, omitidas, nil
}

// fotoDe lee una imagen. Si pesa o mide de más (y no es sticker), la reconvierte; si la conversión falla,
// se manda la original.
func (d *Descargador) fotoDe(ctx context.Context, dir, ruta string, i int, em *emisor) (Foto, error) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return Foto{}, err
	}
	info, err := analizarImagen(datos)
	if err != nil {
		return Foto{}, err
	}
	f := Foto{
		Datos: datos, Mimetype: info.Mimetype, Ancho: info.Ancho, Alto: info.Alto,
		ComoSticker: info.Alfa || info.Animada, Animada: info.Animada,
	}
	if f.ComoSticker || !necesitaReconvertir(int64(len(datos)), info.Ancho, info.Alto) {
		return f, nil
	}
	salida := filepath.Join(dir, fmt.Sprintf("foto-%02d.jpg", i))
	em.etapa(EtapaConvirtiendo, 0)
	if err := d.correrFfmpeg(ctx, argsReconvertirFoto(ruta, salida)); err != nil {
		if ctx.Err() != nil {
			return Foto{}, ctx.Err()
		}
		log.Printf("descargas: no pude reconvertir una foto grande; va como llegó")
		return f, nil
	}
	nuevos, err := os.ReadFile(salida)
	if err != nil {
		return f, nil
	}
	ni, err := analizarImagen(nuevos)
	if err != nil {
		return f, nil
	}
	return Foto{Datos: nuevos, Mimetype: ni.Mimetype, Ancho: ni.Ancho, Alto: ni.Alto}, nil
}
