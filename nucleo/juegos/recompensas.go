package juegos

// Recompensas con espera: /diario, /trabajar y /crimen. Montos, esperas y textos de economia.js.

// Listas de textos al azar (en el mismo orden que el escritorio).
var trabajos = []string{
	"Repartiste pizzas toda la tarde", "Arreglaste la compu de un vecino", "Vendiste empanadas en la plaza",
	"Paseaste seis perros a la vez", "Hiciste de DJ en un cumpleaños", "Lavaste autos en la esquina",
	"Diste clases particulares", "Cuidaste el kiosco de tu tío",
}

var crimenesBien = []string{
	"Vendiste entradas truchas para un recital", "Te colaste en un casamiento y te llevaste los regalos",
	"Hackeaste la máquina de gaseosas", "Revendiste figuritas repetidas a precio de oro",
}

var crimenesMal = []string{
	"Te agarró la policía saliendo por la ventana", "El perro del dueño te corrió tres cuadras",
	"Te reconocieron por las cámaras", "Tu cómplice te delató",
}

// elegir toma un elemento de la lista con la fuente de azar inyectada.
func (m *Motor) elegir(lista []string) string {
	i := int(m.azar() * float64(len(lista)))
	if i >= len(lista) {
		i = len(lista) - 1
	}
	return lista[i]
}

func (e *ejecucion) diario() (Respuesta, error) {
	if falta := e.faltaPara("diario"); falta > 0 {
		return e.listo("Recompensa diaria", "Ya la reclamaste. Volvé en "+negrita(tiempo(falta))+".")
	}
	premio := int64(e.m.ajustes.DiarioPremio)
	e.yo.Esperas["diario"] = e.ahora
	e.yo.Mano += premio
	return e.listo("Recompensa diaria", "Recibiste "+negrita(plata(premio))+" monedas.", e.enMano())
}

func (e *ejecucion) trabajar() (Respuesta, error) {
	if falta := e.faltaPara("trabajar"); falta > 0 {
		return e.listo("Trabajo", "Estás cansado. Podés volver a trabajar en "+negrita(tiempo(falta))+".")
	}
	pago := e.m.entre(int64(e.m.ajustes.TrabajarMin), int64(e.m.ajustes.TrabajarMax))
	e.yo.Esperas["trabajar"] = e.ahora
	e.yo.Mano += pago
	trabajo := e.m.elegir(trabajos)
	return e.listo("Trabajo", trabajo+" y ganaste "+negrita(plata(pago))+" monedas.", e.enMano())
}

func (e *ejecucion) crimen() (Respuesta, error) {
	if falta := e.faltaPara("crimen"); falta > 0 {
		return e.listo("Crimen", "La policía te está buscando. Esperá "+negrita(tiempo(falta))+".")
	}
	a := e.m.ajustes
	e.yo.Esperas["crimen"] = e.ahora
	if e.m.azar() < a.CrimenAcierto {
		botin := e.m.entre(int64(a.CrimenMin), int64(a.CrimenMax))
		e.yo.Mano += botin
		bien := e.m.elegir(crimenesBien)
		return e.listo("Crimen", bien+" y te llevaste "+negrita(plata(botin))+" monedas.", e.enMano())
	}
	multa := e.m.entre(int64(a.CrimenMultaMin), int64(a.CrimenMultaMax))
	if multa > e.yo.Mano {
		multa = e.yo.Mano // nunca queda negativo
	}
	e.yo.Mano -= multa
	mal := e.m.elegir(crimenesMal)
	linea := "No tenías nada encima, así que te soltaron."
	if multa > 0 {
		linea = "Pagaste " + negrita(plata(multa)) + " monedas de multa."
	}
	return e.listo("Crimen", mal+".", linea, e.enMano())
}
