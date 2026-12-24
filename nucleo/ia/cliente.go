// Comunicación HTTP con los proveedores. Un solo cliente para todos: las diferencias están en
// particularidades (proveedores.go). Ningún error lleva la clave.
package ia

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// fallo es un error de un intento con una clave. Su texto es seguro para guardar y mostrar.
// pausa solo se llena con un 429: la clave se deja en pausa sin borrarla.
type fallo struct {
	motivo string
	pausa  time.Duration
}

func (f *fallo) Error() string { return f.motivo }

// respuestaChat es la parte de la respuesta de chat que usamos. El razonamiento va en otro campo y se ignora.
type respuestaChat struct {
	Choices []struct {
		Message struct {
			Content   string      `json:"content"`
			ToolCalls []llamadaOA `json:"tool_calls"`
		} `json:"message"`
	} `json:"choices"`
}

// llamadaOA es una llamada a herramienta en formato OpenAI. Los argumentos vienen como texto JSON.
type llamadaOA struct {
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

// errSinTools marca que el proveedor (o el modelo) no acepta el campo tools: se reintenta sin herramientas.
var errSinTools = errors.New("el proveedor no acepta herramientas")

// mencionaTools dice si el cuerpo de un error habla de tools, tool_choice o function (y por eso el reintento
// sin herramientas). El cuerpo nunca se devuelve ni se guarda.
func mencionaTools(datos []byte) bool {
	t := strings.ToLower(string(datos))
	return strings.Contains(t, "tool") || strings.Contains(t, "function")
}

func (m *Motor) urlBaseDe(cl Clave) (string, error) {
	if cl.Proveedor == "compatible" {
		if cl.URLBase == "" {
			return "", &fallo{motivo: "Falta la URL base de la clave."}
		}
		return cl.URLBase, nil
	}
	p, ok := buscarProveedor(cl.Proveedor)
	if !ok {
		return "", &fallo{motivo: "Proveedor desconocido."}
	}
	return p.URLBase, nil
}

// pedir hace una petición al proveedor de la clave, con el tiempo máximo por intento.
// cuerpo nil significa sin cuerpo (GET). Devuelve el código, el cuerpo y las cabeceras.
func (m *Motor) pedir(ctx context.Context, cl Clave, metodo, ruta string, cuerpo map[string]any) (int, []byte, http.Header, error) {
	base, err := m.urlBaseDe(cl)
	if err != nil {
		return 0, nil, nil, err
	}
	var rd io.Reader
	if cuerpo != nil {
		for _, k := range particularidades[cl.Proveedor].Omitir {
			delete(cuerpo, k)
		}
		b, err := json.Marshal(cuerpo)
		if err != nil {
			return 0, nil, nil, &fallo{motivo: "No pude armar la petición."}
		}
		rd = bytes.NewReader(b)
	}

	ctx, cancel := context.WithTimeout(ctx, m.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, metodo, base+ruta, rd)
	if err != nil {
		return 0, nil, nil, &fallo{motivo: "La URL base de la clave no es válida."}
	}
	req.Header.Set("Authorization", "Bearer "+cl.Clave)
	req.Header.Set("Accept", "application/json")
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range particularidades[cl.Proveedor].Cabeceras {
		req.Header.Set(k, v)
	}

	res, err := m.cliente.Do(req)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return 0, nil, nil, &fallo{motivo: "Tiempo agotado sin respuesta del proveedor."}
		}
		return 0, nil, nil, &fallo{motivo: "Sin conexión con el proveedor."}
	}
	defer res.Body.Close()
	datos, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return 0, nil, nil, &fallo{motivo: "Se cortó la respuesta del proveedor."}
	}
	return res.StatusCode, datos, res.Header, nil
}

// clasificar convierte un código HTTP de error en un fallo con su motivo. Es la tabla de errores de todos los proveedores.
func (m *Motor) clasificar(status int, datos []byte, cab http.Header) error {
	switch {
	case status == 401 || status == 403:
		return &fallo{motivo: "Clave inválida o vencida."}
	case status == 402:
		return &fallo{motivo: "Sin crédito en esa cuenta."}
	case status == 404:
		return &fallo{motivo: "El modelo no existe en este proveedor."}
	case status == 400:
		if strings.Contains(strings.ToLower(string(datos)), "model") {
			return &fallo{motivo: "El modelo no existe en este proveedor."}
		}
		return &fallo{motivo: "El proveedor rechazó la petición (400)."}
	case status == 429:
		return &fallo{motivo: "Límite alcanzado.", pausa: m.esperaRetry(cab.Get("Retry-After"))}
	case status >= 500:
		return &fallo{motivo: fmt.Sprintf("El proveedor tiene problemas (%d).", status)}
	default:
		return &fallo{motivo: fmt.Sprintf("Error HTTP %d del proveedor.", status)}
	}
}

// esperaRetry lee Retry-After (segundos o fecha). Si no sirve, espera 60 s.
func (m *Motor) esperaRetry(h string) time.Duration {
	h = strings.TrimSpace(h)
	if s, err := strconv.Atoi(h); err == nil {
		if s > 0 {
			return time.Duration(s) * time.Second
		}
		return pausaPorDefecto
	}
	if t, err := http.ParseTime(h); err == nil {
		if d := t.Sub(m.ahora()); d > 0 {
			return d
		}
	}
	return pausaPorDefecto
}

const pausaPorDefecto = 60 * time.Second

// salidaChat es lo que trae una consulta de chat: el contenido sin limpiar y la primera llamada a herramienta
// (las demás se ignoran). Ninguna de las dos cosas trae la clave.
type salidaChat struct {
	contenido string
	llamada   *llamadaOA
}

// esfuerzoRazonamiento es cuánto razonan los modelos que razonan. Es fijo a propósito (no hay ajuste): para
// elegir una herramienta o contestar en un chat alcanza, y responde más rápido.
const esfuerzoRazonamiento = "low"

// ponerRazonamiento agrega el esfuerzo al pedido con el campo de cada proveedor: OpenRouter usa el objeto
// "reasoning"; los demás, "reasoning_effort" (formato OpenAI).
func ponerRazonamiento(cuerpo map[string]any, proveedor string) {
	if proveedor == "openrouter" {
		cuerpo["reasoning"] = map[string]any{"effort": esfuerzoRazonamiento}
		return
	}
	cuerpo["reasoning_effort"] = esfuerzoRazonamiento
}

// rechazaRazonamiento dice si el error es porque el modelo no acepta el esfuerzo de razonamiento.
func rechazaRazonamiento(status int, datos []byte) bool {
	return (status == http.StatusBadRequest || status == http.StatusUnprocessableEntity) &&
		strings.Contains(strings.ToLower(string(datos)), "reasoning")
}

// pedirChat hace una consulta de chat con una clave. Con herramientas (no vacías) manda tools y
// tool_choice "auto". Si el proveedor rechaza el campo tools, devuelve errSinTools (sin fallo ni pausa).
func (m *Motor) pedirChat(ctx context.Context, cl Clave, mensajes []mensaje, maxTokens int, temp float64, herramientas []map[string]any) (salidaChat, error) {
	cuerpo := map[string]any{
		"model":       cl.Modelo,
		"messages":    mensajes,
		"max_tokens":  maxTokens,
		"temperature": temp,
	}
	if len(herramientas) > 0 {
		cuerpo["tools"] = herramientas
		cuerpo["tool_choice"] = "auto"
	}
	conRazonamiento := !m.sinSoporteRazonamiento(cl)
	if conRazonamiento {
		ponerRazonamiento(cuerpo, cl.Proveedor)
	}
	status, datos, cab, err := m.pedir(ctx, cl, http.MethodPost, "/chat/completions", cuerpo)
	if err != nil {
		return salidaChat{}, err
	}
	if conRazonamiento && rechazaRazonamiento(status, datos) {
		// Muchos modelos no tienen ese ajuste: se repite sin él y se recuerda para las próximas consultas.
		m.recordarSinRazonamiento(cl)
		delete(cuerpo, "reasoning")
		delete(cuerpo, "reasoning_effort")
		status, datos, cab, err = m.pedir(ctx, cl, http.MethodPost, "/chat/completions", cuerpo)
		if err != nil {
			return salidaChat{}, err
		}
	}
	if status != http.StatusOK {
		if len(herramientas) > 0 && (status == http.StatusBadRequest || status == http.StatusUnprocessableEntity) && mencionaTools(datos) {
			return salidaChat{}, errSinTools
		}
		return salidaChat{}, m.clasificar(status, datos, cab)
	}
	var r respuestaChat
	if err := json.Unmarshal(datos, &r); err != nil {
		return salidaChat{}, &fallo{motivo: "Respuesta ilegible del proveedor."}
	}
	if len(r.Choices) == 0 {
		return salidaChat{}, &fallo{motivo: "Respuesta vacía del proveedor."}
	}
	msg := r.Choices[0].Message
	s := salidaChat{contenido: msg.Content}
	if len(msg.ToolCalls) > 0 {
		s.llamada = &msg.ToolCalls[0]
	}
	return s, nil
}

// validarProbe dice si la respuesta de ProbarClave sirve: 200 y con choices.
func validarProbe(status int, datos []byte, cab http.Header, m *Motor) error {
	if status != http.StatusOK {
		return m.clasificar(status, datos, cab)
	}
	var r respuestaChat
	if err := json.Unmarshal(datos, &r); err != nil || len(r.Choices) == 0 {
		return &fallo{motivo: "Respuesta ilegible del proveedor."}
	}
	return nil
}

// Modelos devuelve los ids de modelo que lista el proveedor de esa clave (GET /models), ordenados.
func (m *Motor) Modelos(ctx context.Context, id string) ([]string, error) {
	cl, err := m.claveCopia(id)
	if err != nil {
		return nil, err
	}
	status, datos, cab, err := m.pedir(ctx, cl, http.MethodGet, "/models", nil)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, m.clasificar(status, datos, cab)
	}
	var r struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(datos, &r); err != nil {
		return nil, &fallo{motivo: "Respuesta ilegible del proveedor."}
	}
	ids := make([]string, 0, len(r.Data))
	for _, d := range r.Data {
		if d.ID != "" {
			ids = append(ids, d.ID)
		}
	}
	sort.Strings(ids)
	return ids, nil
}
