package juegos

// /robar: intenta quitarle monedas (en mano) a otra persona. Mueve monedas de otra persona, por eso
// es "avanzada" y viene apagada. Reglas y textos de economia.js.

import "fmt"

func (e *ejecucion) robar() (Respuesta, error) {
	victimaID := e.ctx.Objetivo
	if victimaID == "" {
		return e.listo("Robo", "Mencioná a quién. Ejemplo: "+codigo("/robar @persona"))
	}
	if victimaID == e.ctx.UsuarioID {
		return e.listo("Robo", "No podés robarte a vos mismo.")
	}
	if falta := e.faltaPara("robar"); falta > 0 {
		return e.listo("Robo", "Todavía te vigilan. Esperá "+negrita(tiempo(falta))+".")
	}
	victima := e.m.cuenta(e.grupo, victimaID)
	if victima.Mano < 1 {
		return e.listo("Robo", e.mencionar(victimaID)+" no tiene monedas encima. Lo que está en el banco no se puede robar.")
	}
	e.yo.Esperas["robar"] = e.ahora
	a := e.m.ajustes
	if e.m.azar() < a.RobarAcierto {
		parte := a.RobarParteMin + e.m.azar()*(a.RobarParteMax-a.RobarParteMin)
		botin := int64(float64(victima.Mano) * parte)
		if botin < 1 {
			botin = 1
		}
		if botin > victima.Mano {
			botin = victima.Mano
		}
		victima.Mano -= botin
		e.yo.Mano += botin
		return e.listo("Robo", fmt.Sprintf("Le robaste %s monedas a %s.", negrita(plata(botin)), e.mencionar(victimaID)), e.enMano())
	}
	multa := e.m.entre(int64(a.RobarMultaMin), int64(a.RobarMultaMax))
	if multa > e.yo.Mano {
		multa = e.yo.Mano // nunca queda negativo
	}
	e.yo.Mano -= multa
	victima.Mano += multa
	linea := "No tenías nada para pagarle."
	if multa > 0 {
		linea = "Le tuviste que pagar " + negrita(plata(multa)) + " monedas."
	}
	return e.listo("Robo", e.mencionar(victimaID)+" te descubrió.", linea, e.enMano())
}
