package descargas

// Tipos del resultado de Contenido (contrato en descargas/PLANES.md). Contenido baja lo que haya en un
// enlace: un video (también una presentación de fotos con música armada como video) o una o varias fotos.

// FotosMaximas es el tope de fotos por enlace. Las que sobran se cuentan en Resultado.Omitidas.
const FotosMaximas = 10

// VideosMaximos es el tope de videos por enlace. Los que sobran se cuentan en Resultado.VideosOmitidos.
const VideosMaximos = 5

// Foto es una imagen lista para mandar.
type Foto struct {
	Datos       []byte
	Mimetype    string // "image/jpeg", "image/png", "image/webp" o "image/gif"
	Ancho, Alto int
	// ComoSticker: la imagen tiene transparencia o es animada; el bot la manda como sticker
	// (y si la conversión falla, como foto).
	ComoSticker bool
	// Animada: GIF o WebP con más de un cuadro. Solo tiene sentido con ComoSticker.
	Animada bool
}

// Resultado es lo que devuelve Contenido. Trae Video, Fotos o los dos si la publicación es mixta (nunca los
// dos vacíos si no hubo error).
type Resultado struct {
	Titulo string // pie para el mensaje, ya limpio (sin "2.9K reactions · 172 shares |")
	Video  *Video // video listo (H.264 + AAC, faststart); ComoDocumento si no entra como video
	// MasVideos son los demás videos de la publicación, en orden. Solo hay si también hay Video.
	MasVideos []*Video
	// VideosOmitidos cuenta los videos que no se mandan: por el tope, por tamaño o porque no se pudieron bajar.
	VideosOmitidos int
	Fotos          []Foto // hasta FotosMaximas
	Omitidas       int    // fotos que no se mandaron por el tope
	Plan           string // plan que funcionó: "gallery-dl", "yt-dlp", "vxtwitter", "vista previa" o "directo" (para el registro)
	// Sensible: la publicación está marcada como sensible (possibly_sensitive de vxTwitter o sensitive de
	// gallery-dl, si el JSON de metadatos lo trae). Sin dato, false.
	Sensible bool
}

// Videos devuelve todos los videos del resultado, en orden.
func (r *Resultado) Videos() []*Video {
	if r.Video == nil {
		return nil
	}
	return append([]*Video{r.Video}, r.MasVideos...)
}
