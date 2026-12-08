package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/types"

	"laboticaria/nucleo/juegos"
	"laboticaria/nucleo/wa"
)

const (
	// plazoGifInteraccion limita todo el GIF de una interacción (buscar, bajar y convertir). Pasado,
	// el comando manda solo el texto.
	plazoGifInteraccion = 10 * time.Second
	maxBytesGifBajado   = 15 << 20
	maxGifsRecientes    = 60
)

// enviarGifDatos manda un MP4 mudo como GIF (gifPlayback), con el texto como pie y las menciones.
// Sin enviador de medios o sin conversor, devuelve error (el llamador manda solo texto).
func (b *Bot) enviarGifDatos(ctx context.Context, chat types.JID, cita *wa.Cita, mp4 []byte, pie string, menciones []string) error {
	m, ok := b.envio.(enviadorMedios)
	if !ok {
		return errSinFuncion
	}
	var seg, ancho, alto int
	var miniatura []byte
	if conv := b.conversorActual(); conv != nil {
		if w, h, s, err := conv.Dimensiones(ctx, mp4); err == nil {
			ancho, alto, seg = w, h, int(math.Round(s))
		}
		if jpg, _, _, err := conv.Miniatura(ctx, mp4); err == nil {
			miniatura = jpg
		}
	}
	return m.EnviarGif(ctx, chat, mp4, seg, ancho, alto, miniatura, pie, menciones, cita)
}

// gifInteraccion busca el GIF de una interacción (/abrazar, /besar...). Primero un comando propio de tipo
// "accion" con ese disparo; si no hay, un GIF de nekos.best (categoría del catálogo) convertido a MP4.
// Todo tiene un límite de 10 s. ok=false: el comando manda solo el texto.
func (b *Bot) gifInteraccion(ctx context.Context, palabra, id string) ([]byte, bool) {
	ctx, cancelar := context.WithTimeout(ctx, plazoGifInteraccion)
	defer cancelar()
	if b.propios != nil {
		for _, d := range []string{palabra, id} {
			if ruta, ok := b.propios.GifDeAccion(d); ok {
				if datos, err := os.ReadFile(ruta); err == nil {
					return datos, true
				}
			}
		}
	}
	_, categoria, ok := juegos.GifDeInteraccion(id)
	if !ok || categoria == "" {
		return nil, false
	}
	conv := b.conversorActual()
	gc, ok := conv.(conversorGif)
	if !ok {
		return nil, false
	}
	gif, err := b.bajarGifCategoria(ctx, categoria)
	if err != nil {
		logGif("categoría %s: %v", categoria, err)
		return nil, false
	}
	dir, err := os.MkdirTemp("", "boticaria-gif-")
	if err != nil {
		return nil, false
	}
	defer os.RemoveAll(dir)
	entrada, salida := filepath.Join(dir, "entrada.gif"), filepath.Join(dir, "salida.mp4")
	if err := os.WriteFile(entrada, gif, 0o600); err != nil {
		return nil, false
	}
	if err := gc.GifAMP4(ctx, entrada, salida); err != nil {
		logGif("conversión: %v", err)
		return nil, false
	}
	datos, err := os.ReadFile(salida)
	if err != nil {
		return nil, false
	}
	return datos, true
}

// bajarGifCategoria elige un GIF de nekos.best de la categoría (evita repetir los últimos) y lo baja.
func (b *Bot) bajarGifCategoria(ctx context.Context, categoria string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://nekos.best/api/v2/"+url.PathEscape(categoria)+"?amount=20", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "boticaria-nucleo")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("nekos.best respondió %d", resp.StatusCode)
	}
	var datos struct {
		Results []struct {
			URL string `json:"url"`
		} `json:"results"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&datos); err != nil {
		return nil, err
	}
	var lista []string
	for _, r := range datos.Results {
		if strings.HasPrefix(r.URL, "https://") {
			lista = append(lista, r.URL)
		}
	}
	if len(lista) == 0 {
		return nil, errors.New("sin GIF en la categoría")
	}
	elegido := b.elegirGifNuevo(lista)
	req, err = http.NewRequestWithContext(ctx, http.MethodGet, elegido, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "boticaria-nucleo")
	gr, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer gr.Body.Close()
	if gr.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("el GIF respondió %d", gr.StatusCode)
	}
	return io.ReadAll(io.LimitReader(gr.Body, maxBytesGifBajado))
}

// elegirGifNuevo devuelve una dirección al azar que no esté entre las últimas usadas.
func (b *Bot) elegirGifNuevo(lista []string) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	recientes := map[string]bool{}
	for _, u := range b.gifsRecientes {
		recientes[u] = true
	}
	var nuevos []string
	for _, u := range lista {
		if !recientes[u] {
			nuevos = append(nuevos, u)
		}
	}
	if len(nuevos) == 0 {
		nuevos = lista
	}
	elegido := nuevos[rand.IntN(len(nuevos))]
	b.gifsRecientes = append(b.gifsRecientes, elegido)
	if len(b.gifsRecientes) > maxGifsRecientes {
		b.gifsRecientes = b.gifsRecientes[1:]
	}
	return elegido
}

func logGif(formato string, args ...any) {
	log.Printf("[bot] GIF de interacción: "+formato, args...)
}

// ConvertirGif convierte un GIF a MP4 mudo con el ffmpeg del motor. Lo usa el paquete propios al
// subir un GIF. Error si no hay conversor.
func (b *Bot) ConvertirGif(ctx context.Context, origen, destino string) error {
	gc, ok := b.conversorActual().(conversorGif)
	if !ok {
		return errSinConversor
	}
	return gc.GifAMP4(ctx, origen, destino)
}
