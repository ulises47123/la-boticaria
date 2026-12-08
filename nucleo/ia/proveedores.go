// Proveedores de IA y sus particularidades.
//
// Todos hablan el formato de chat de OpenAI: POST {URLBase}/chat/completions con
// "Authorization: Bearer <clave>". Lo que cambia entre proveedores son la URL base,
// los modelos, las cabeceras extra y los parámetros que rechazan.
//
// Fuentes (consultadas al escribir este archivo; lo no verificado está marcado):
//
//	OpenRouter: https://openrouter.ai/docs/api-reference/overview , .../errors , https://openrouter.ai/docs/faq
//	Groq:       https://console.groq.com/docs/openai , https://console.groq.com/docs/models , https://console.groq.com/docs/rate-limits
//	NVIDIA:     https://docs.api.nvidia.com/nim/reference/llm-apis
//	xAI:        https://docs.grok.com/docs/api-reference (redirección de docs.x.ai)
package ia

import (
	"errors"
	"fmt"
	"strings"
)

// Proveedor describe un servicio de IA que se puede usar con una clave.
type Proveedor struct {
	ID, Nombre, URLBase, URLCrearClave, URLDocs, ModeloPorDefecto, PrefijoClave string
	Gratis                                                                      string // nota corta: si tiene modelos gratis y cómo
}

// tablaProveedores es la única lista de proveedores. Para sumar uno, agregalo acá.
var tablaProveedores = []Proveedor{
	{
		ID:               "openrouter",
		Nombre:           "OpenRouter",
		URLBase:          "https://openrouter.ai/api/v1",
		URLCrearClave:    "https://openrouter.ai/settings/keys", // verificado: 307 a inicio de sesión
		URLDocs:          "https://openrouter.ai/docs",
		ModeloPorDefecto: "google/gemma-4-31b-it:free", // verificado en GET /api/v1/models (gratis, chat)
		PrefijoClave:     "sk-or-",
		Gratis:           "Hay modelos gratis: el id termina en :free (variante propia con sus límites).",
	},
	{
		ID:               "groq",
		Nombre:           "Groq",
		URLBase:          "https://api.groq.com/openai/v1",
		URLCrearClave:    "https://console.groq.com/keys", // verificado: 200
		URLDocs:          "https://console.groq.com/docs",
		ModeloPorDefecto: "openai/gpt-oss-20b", // verificado en console.groq.com/docs/models
		PrefijoClave:     "gsk_",
		Gratis:           "Plan gratis con límites por minuto y por día (console.groq.com/docs/rate-limits).",
	},
	{
		ID:               "nvidia",
		Nombre:           "NVIDIA",
		URLBase:          "https://integrate.api.nvidia.com/v1",
		URLCrearClave:    "https://build.nvidia.com/settings/api-keys", // verificado: 200
		URLDocs:          "https://docs.api.nvidia.com/nim/reference/llm-apis",
		ModeloPorDefecto: "meta/llama-3.1-8b-instruct", // verificado en la página build.nvidia.com/meta/llama-3_1-8b-instruct
		PrefijoClave:     "nvapi-",                     // NO verificado (sin fuente en las páginas consultadas): convención habitual
		Gratis:           "Acceso de prueba con créditos al registrarse en build.nvidia.com (NO verificado).",
	},
	{
		ID:               "xai",
		Nombre:           "xAI (Grok)",
		URLBase:          "https://api.x.ai/v1",
		URLCrearClave:    "https://console.x.ai", // verificado: 200 con UA de navegador (sin UA responde 403 de Cloudflare)
		URLDocs:          "https://docs.grok.com/developers/rest-api-reference/inference/responses",
		ModeloPorDefecto: "grok-4.7", // verificado en docs.grok.com/developers/models
		PrefijoClave:     "xai-",     // NO verificado en la doc
		Gratis:           "",
	},
	{
		ID:            "compatible",
		Nombre:        "Compatible (OpenAI)",
		URLBase:       "", // la pone el usuario
		URLCrearClave: "",
		URLDocs:       "",
		PrefijoClave:  "",
		Gratis:        "Cualquier API compatible con OpenAI: hay que poner la URL base y el modelo.",
	},
}

// particularidad son los ajustes que cada proveedor necesita además del formato común.
type particularidad struct {
	Cabeceras map[string]string // cabeceras extra
	Omitir    []string          // parámetros que el proveedor rechaza: no se mandan
}

// particularidades por proveedor. Hoy no mandamos logprobs, n ni penalidades, así que
// las listas de Omitir son una defensa por si se agregan después.
var particularidades = map[string]particularidad{
	"openrouter": {Cabeceras: map[string]string{"X-Title": "La Boticaria"}},
	"groq":       {Omitir: []string{"logprobs", "logit_bias", "top_logprobs", "n"}},
	"xai":        {Omitir: []string{"frequency_penalty", "presence_penalty"}},
}

// Proveedores devuelve la lista de proveedores disponibles, en orden.
func Proveedores() []Proveedor {
	out := make([]Proveedor, len(tablaProveedores))
	copy(out, tablaProveedores)
	return out
}

func buscarProveedor(id string) (Proveedor, bool) {
	for _, p := range tablaProveedores {
		if p.ID == id {
			return p, true
		}
	}
	return Proveedor{}, false
}

const comillas = "\"'`"

// limpiarClave quita espacios, saltos de línea, comillas y un "Bearer " pegado por error.
func limpiarClave(s string) string {
	s = strings.Trim(s, comillas+" \t\r\n")
	campos := strings.Fields(s)
	if len(campos) >= 2 && strings.EqualFold(campos[0], "Bearer") {
		campos = campos[1:]
	}
	return strings.Trim(strings.Join(campos, ""), comillas)
}

// avisoPrefijo devuelve el aviso si la clave no tiene el prefijo del proveedor. No rechaza nada.
func avisoPrefijo(p Proveedor, clave string) string {
	if p.PrefijoClave == "" || strings.HasPrefix(clave, p.PrefijoClave) {
		return ""
	}
	return fmt.Sprintf("El formato no parece de %s; probala con el botón Probar", p.Nombre)
}

// modeloFinal usa el modelo del proveedor si el usuario no puso ninguno.
func modeloFinal(p Proveedor, modelo string) (string, error) {
	m := strings.TrimSpace(modelo)
	if m == "" {
		m = p.ModeloPorDefecto
	}
	if m == "" {
		return "", errors.New("Falta el nombre del modelo.")
	}
	return m, nil
}

// normalizarURLBase limpia la URL de un proveedor compatible: sin barra final ni /chat/completions.
func normalizarURLBase(s string) (string, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimRight(s, "/")
	s = strings.TrimSuffix(s, "/chat/completions")
	s = strings.TrimRight(s, "/")
	if s == "" {
		return "", errors.New("Falta la URL base.")
	}
	if !strings.HasPrefix(s, "https://") && !strings.HasPrefix(s, "http://") {
		return "", errors.New("La URL base tiene que empezar con https:// o http://")
	}
	return s, nil
}
