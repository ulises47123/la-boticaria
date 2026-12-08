package juegos

// Juegos de azar: cara o cruz y la ruleta europea (0 a 36). Reglas y textos de economia.js.

import (
	"fmt"
	"regexp"
	"strings"
)

// Colores de la ruleta europea. El 0 es verde.
var rojos = map[int]bool{1: true, 3: true, 5: true, 7: true, 9: true, 12: true, 14: true, 16: true, 18: true,
	19: true, 21: true, 23: true, 25: true, 27: true, 30: true, 32: true, 34: true, 36: true}

// colorDe devuelve "verde", "rojo" o "negro" para una casilla.
func colorDe(n int) string {
	switch {
	case n == 0:
		return "verde"
	case rojos[n]:
		return "rojo"
	default:
		return "negro"
	}
}

var reNumeroRuleta = regexp.MustCompile(`^\d{1,2}$`)

// colorDePalabra traduce un color escrito (en español o inglés) a su nombre canónico.
var colorDePalabra = map[string]string{
	"rojo": "rojo", "red": "rojo", "negro": "negro", "black": "negro", "verde": "verde", "green": "verde",
}

func (e *ejecucion) caraOCruz() (Respuesta, error) {
	lado := ""
	for _, a := range e.args {
		l := strings.ToLower(a)
		if l == "cara" || l == "cruz" || l == "heads" || l == "tails" {
			lado = l
			break
		}
	}
	var apuesta int64
	hayApuesta := false
	for _, a := range e.args {
		if n, ok := cantidadDe(a, e.yo.Mano); ok {
			apuesta, hayApuesta = n, true
			break
		}
	}
	if !hayApuesta {
		return e.listo("Cara o cruz", "Decime cuánto apostás. Ejemplo: "+codigo("/caraocruz 100 cara"))
	}
	if apuesta < 1 {
		return e.listo("Cara o cruz", "La apuesta tiene que ser de al menos 1 moneda.")
	}
	if apuesta > e.yo.Mano {
		return e.listo("Cara o cruz", "No te alcanza. "+e.enMano()+".")
	}
	elegido := "cara"
	if lado == "cruz" || lado == "tails" {
		elegido = "cruz"
	}
	salio := "cruz"
	if e.m.azar() < e.m.ajustes.CaraProbabilidad {
		salio = "cara"
	}
	gano := salio == elegido
	if gano {
		e.yo.Mano += apuesta
	} else {
		e.yo.Mano -= apuesta
	}
	resultado := "Perdiste " + negrita(plata(apuesta)) + " monedas."
	if gano {
		resultado = "Ganaste " + negrita(plata(apuesta)) + " monedas."
	}
	return e.listo("Cara o cruz", fmt.Sprintf("Elegiste %s y salió %s.", negrita(elegido), negrita(salio)),
		resultado, e.enMano())
}

func (e *ejecucion) ruleta() (Respuesta, error) {
	ejemplo := "Ejemplo: " + codigo("/ruleta rojo 100") + " o " + codigo("/ruleta 17 100")
	color := ""
	var resto []string
	for _, a := range e.args {
		l := strings.ToLower(a)
		if c, ok := colorDePalabra[l]; ok {
			if color == "" {
				color = c
			}
			continue
		}
		resto = append(resto, l)
	}
	numero := -1
	if color == "" {
		// sin color: el primer número (0 a 36) es la casilla y el segundo la cantidad
		if len(resto) < 2 || !reNumeroRuleta.MatchString(resto[0]) || atoi(resto[0]) > 36 {
			return e.listo("Ruleta", "Elegí rojo, negro, verde o un número del 0 al 36, y cuánto apostás.", ejemplo)
		}
		numero = atoi(resto[0])
		resto = resto[1:]
	}
	escrita := ""
	if len(resto) > 0 {
		escrita = resto[0]
	}
	apuesta, ok := cantidadDe(escrita, e.yo.Mano)
	if !ok {
		return e.listo("Ruleta", "Falta cuánto apostás.", ejemplo)
	}
	if apuesta < 1 {
		return e.listo("Ruleta", "La apuesta tiene que ser de al menos 1 moneda.")
	}
	if apuesta > e.yo.Mano {
		return e.listo("Ruleta", "No te alcanza. "+e.enMano()+".")
	}
	salio := int(e.m.azar() * 37)
	colorSalio := colorDe(salio)
	var gano bool
	var apostadoA string
	if numero >= 0 {
		gano = salio == numero
		apostadoA = fmt.Sprint(numero)
	} else {
		gano = colorSalio == color
		apostadoA = color
	}
	var premio int64
	if gano {
		// rojo o negro: se gana lo apostado (se devuelve el doble); verde o número: 35 veces
		veces := e.m.ajustes.RuletaGanaColor
		if numero >= 0 || color == "verde" {
			veces = e.m.ajustes.RuletaGanaNumero
		}
		premio = apuesta * int64(veces)
	} else {
		premio = -apuesta
	}
	e.yo.Mano += premio
	resultado := "Perdiste " + negrita(plata(apuesta)) + " monedas."
	if gano {
		resultado = "Ganaste " + negrita(plata(premio)) + " monedas."
	}
	return e.listo("Ruleta",
		fmt.Sprintf("Apostaste %s al %s.", negrita(plata(apuesta)), negrita(apostadoA)),
		fmt.Sprintf("La bola cayó en el %s %s.", negrita(fmt.Sprint(salio)), colorSalio),
		resultado, e.enMano())
}

// atoi convierte un texto de 1 o 2 dígitos (ya validado) a número.
func atoi(s string) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}
