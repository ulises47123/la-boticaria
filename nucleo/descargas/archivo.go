package descargas

import (
	"context"
	"os"
	"path/filepath"
	"time"
)

// Archivo convierte un video que mandaron por WhatsApp (en cualquier formato que ffmpeg entienda) al mismo
// MP4 que sale de Contenido: H.264 + AAC, hasta 720 px, y comprimido o como documento si pesa mucho.
func (d *Descargador) Archivo(ctx context.Context, datos []byte, titulo string, avance Avance) (*Video, error) {
	if d.FFmpeg == "" {
		return nil, ErrorUsuario{Texto: "ffmpeg no está configurado."}
	}
	var v *Video
	err := d.ejecutar(ctx, avance, func(ctx context.Context, dir string, em *emisor) error {
		em.etapa(EtapaConvirtiendo, 0)
		entrada := filepath.Join(dir, "entrada")
		if err := os.WriteFile(entrada, datos, 0o600); err != nil {
			return ErrorUsuario{Texto: "No pude guardar el archivo para convertirlo.", Detalle: err.Error()}
		}
		info, err := d.probar(ctx, entrada)
		if err != nil {
			return err
		}
		if info.Codec == "" {
			return ErrorUsuario{Texto: "Ese archivo no tiene video o está dañado."}
		}
		lim := d.limites()
		// se mira antes de convertir, para no trabajar varios minutos en un video que no se va a mandar
		if limite := time.Duration(lim.MinutosEnlace) * time.Minute; info.Segundos > limite.Seconds() {
			return ErrorUsuario{Texto: limiteTexto(modoEnlace, lim.MinutosEnlace)}
		}
		v, err = d.videoListo(ctx, entrada, dir, titulo, info.Segundos, lim, em)
		if err != nil {
			return err
		}
		em.etapa(EtapaListo, 100)
		return nil
	})
	if err != nil {
		return nil, publico(err)
	}
	return v, nil
}
