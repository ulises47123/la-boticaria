package descargas

// Tipos del resultado de Contenido (contrato en descargas/PLANES.md). Contenido baja lo que haya en un
// enlace: un video (también una presentación de fotos con música armada como video) o una o varias fotos.

// FotosMaximas es el tope de fotos por enlace. Las que sobran se cuentan en Resultado.Omitidas.
const FotosMaximas = 10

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

// Resultado es lo que devuelve Contenido. Trae Video o Fotos (nunca los dos vacíos si no hubo error).
type Resultado struct {
	Titulo   string // pie para el mensaje, ya limpio (sin "2.9K reactions · 172 shares |")
	Video    *Video // video listo (H.264 + AAC, faststart); ComoDocumento si no entra como video
	Fotos    []Foto // hasta FotosMaximas
	Omitidas int    // fotos que no se mandaron por el tope
	Plan     string // plan que funcionó: "gallery-dl", "yt-dlp", "vxtwitter", "vista previa" o "directo" (para el registro)
	// Sensible: la publicación está marcada como sensible (possibly_sensitive de vxTwitter o sensitive de
	// gallery-dl, si el JSON de metadatos lo trae). Sin dato, false.
	Sensible bool
}
