package juegos

// Economía básica: saldo, banco (depositar y retirar), pagar, ranking y la info de economía.
// Textos y reglas copiados de economia.js del escritorio.

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// arg devuelve el argumento i (o "" si no hay).
func (e *ejecucion) arg(i int) string {
	if i < len(e.args) {
		return e.args[i]
	}
	return ""
}

func (e *ejecucion) saldo() (Respuesta, error) {
	quien := e.ctx.Objetivo
	if quien == "" {
		quien = e.ctx.UsuarioID
	}
	c := e.m.cuenta(e.grupo, quien)
	return e.listo("Saldo", "Monedas de "+e.mencionar(quien),
		"En mano: "+negrita(plata(c.Mano)),
		"En el banco: "+negrita(plata(c.Banco)),
		"Total: "+negrita(plata(c.Mano+c.Banco)))
}

func (e *ejecucion) depositar() (Respuesta, error) {
	n, ok := cantidadDe(e.arg(0), e.yo.Mano)
	if !ok {
		return e.listo("Banco", "Decime cuánto. Ejemplo: "+codigo("/depositar 500")+" o "+codigo("/depositar todo"))
	}
	if n < 1 || n > e.yo.Mano {
		return e.listo("Banco", "No tenés esa cantidad en mano. "+e.enMano()+".")
	}
	e.yo.Mano -= n
	e.yo.Banco += n
	return e.listo("Banco", "Depositaste "+negrita(plata(n))+" monedas.", e.enMano(),
		"En el banco: "+negrita(plata(e.yo.Banco)))
}

func (e *ejecucion) retirar() (Respuesta, error) {
	n, ok := cantidadDe(e.arg(0), e.yo.Banco)
	if !ok {
		return e.listo("Banco", "Decime cuánto. Ejemplo: "+codigo("/retirar 500")+" o "+codigo("/retirar todo"))
	}
	if n < 1 || n > e.yo.Banco {
		return e.listo("Banco", "No tenés esa cantidad en el banco. En el banco: "+negrita(plata(e.yo.Banco))+".")
	}
	e.yo.Banco -= n
	e.yo.Mano += n
	return e.listo("Banco", "Retiraste "+negrita(plata(n))+" monedas.", e.enMano(),
		"En el banco: "+negrita(plata(e.yo.Banco)))
}

func (e *ejecucion) pagar() (Respuesta, error) {
	destino := e.ctx.Objetivo
	if destino == "" {
		return e.listo("Pagar", "Mencioná a quién. Ejemplo: "+codigo("/pagar @persona 100"))
	}
	if destino == e.ctx.UsuarioID {
		return e.listo("Pagar", "No podés pagarte a vos mismo.")
	}
	n, ok := cantidadDe(e.arg(0), e.yo.Mano)
	if !ok {
		return e.listo("Pagar", "Falta la cantidad. Ejemplo: "+codigo("/pagar @persona 100"))
	}
	if n < 1 || n > e.yo.Mano {
		return e.listo("Pagar", "No tenés esa cantidad en mano. "+e.enMano()+".")
	}
	e.yo.Mano -= n
	e.m.cuenta(e.grupo, destino).Mano += n
	return e.listo("Pagar", "Le diste "+negrita(plata(n))+" monedas a "+e.mencionar(destino)+".", e.enMano())
}

// filaTop es una línea del ranking: persona y total (mano + banco).
type filaTop struct {
	id    string
	total int64
}

func (e *ejecucion) top() (Respuesta, error) {
	var todos []filaTop
	for id, c := range e.m.cuentas[e.grupo] {
		if t := c.Mano + c.Banco; t > 0 {
			todos = append(todos, filaTop{id, t})
		}
	}
	ordenarTop(todos)
	if len(todos) == 0 {
		return e.listo("Ranking", "Todavía nadie tiene monedas. Empezá con "+codigo("/diario"))
	}
	por := int(e.m.ajustes.PorPagina)
	paginas := (len(todos) + por - 1) / por
	pagina := 1
	if v, err := strconv.ParseFloat(e.arg(0), 64); err == nil && !math.IsNaN(v) && v >= 1 {
		pagina = int(v)
	}
	if pagina > paginas {
		pagina = paginas
	}
	desde := (pagina - 1) * por
	hasta := desde + por
	if hasta > len(todos) {
		hasta = len(todos)
	}
	var renglones []string
	for i, f := range todos[desde:hasta] {
		renglones = append(renglones, fmt.Sprintf("%d. %s · %s", desde+i+1, e.mencionar(f.id), negrita(plata(f.total))))
	}
	pie := fmt.Sprintf("Página %d de %d", pagina, paginas)
	for i, f := range todos {
		if f.id == e.ctx.UsuarioID {
			pie += fmt.Sprintf(" · Tu puesto: %d", i+1)
			break
		}
	}
	return e.listo("Ranking del grupo", append(renglones, cursiva(pie))...)
}

func (e *ejecucion) info() (Respuesta, error) {
	var esperas []string
	for _, cosa := range []string{"diario", "trabajar", "crimen", "robar"} {
		falta := e.faltaPara(cosa)
		estado := negrita("disponible")
		if falta > 0 {
			estado = "en " + tiempo(falta)
		}
		esperas = append(esperas, titulo1(cosa)+": "+estado)
	}
	renglones := append([]string{
		"Monedas de " + e.mencionar(e.ctx.UsuarioID),
		"En mano: " + negrita(plata(e.yo.Mano)),
		"En el banco: " + negrita(plata(e.yo.Banco)),
	}, esperas...)
	r, err := e.listo("Tu economía", renglones...)
	if err != nil {
		return r, err
	}
	r.Foto = e.ctx.UsuarioID // el bot manda la foto de perfil con esta respuesta, si la puede ver
	return r, nil
}

// titulo1 pone en mayúscula la primera letra de un ID de comando ("diario" -> "Diario").
func titulo1(s string) string {
	return strings.ToUpper(s[:1]) + s[1:]
}
