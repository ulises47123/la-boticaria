package respaldo

import (
	"fmt"
	"path/filepath"

	"laboticaria/nucleo/ayuda"
	"laboticaria/nucleo/bot"
	"laboticaria/nucleo/ia"
	"laboticaria/nucleo/juegos"
	"laboticaria/nucleo/propios"
)

// parte es una parte del respaldo ya revisada. aplicar la mete en el módulo y devuelve la función que la
// deshace; limpiar borra lo que la preparación dejó en disco (puede ser nil).
type parte struct {
	id      string
	nombre  string
	detalle string
	aplicar func() (func() error, error)
	limpiar func()
}

// revisarParte revisa una parte del zip ya leído, sin tocar nada, y arma su descripción. Con aplicar, además
// prepara la aplicación y exige que el módulo exista en este celular (si no, 409).
func (s *Servicio) revisarParte(id string, l *respaldoLeido, aplicar bool) (parte, error) {
	p := parte{id: id, nombre: nombresPartes[id]}
	switch id {
	case ParteBot:
		datos, err := l.leer("bot/config.json")
		if err != nil {
			return parte{}, err
		}
		c, err := bot.DecodificarConfig(datos)
		if err != nil {
			return parte{}, pedido("La configuración del bot del respaldo no se entiende (%v).", err)
		}
		v, err := bot.ValidarConfig(c)
		if err != nil {
			return parte{}, pedido("La configuración del bot del respaldo no es válida: %v.", err)
		}
		p.detalle = cantidad(len(v.Administradores), "administrador", "administradores") + ", " +
			cantidad(len(v.Permitidos), "chat permitido", "chats permitidos")
		if aplicar {
			if s.bot == nil {
				return parte{}, conflicto("Este celular no tiene «%s».", p.nombre)
			}
			p.aplicar = func() (func() error, error) {
				anterior := s.bot.ConfigCompleta()
				if err := s.bot.ReemplazarConfig(v); err != nil {
					return nil, err
				}
				return func() error { return s.bot.ReemplazarConfig(anterior) }, nil
			}
		}

	case ParteIA:
		datos, err := l.leer("ia/ia.json")
		if err != nil {
			return parte{}, err
		}
		c, err := ia.DecodificarConfig(datos)
		if err != nil {
			return parte{}, pedido("La configuración de la IA del respaldo no se entiende (%v).", err)
		}
		conservar := !l.man.IAConClaves
		if err := ia.ValidarConfig(c, conservar); err != nil {
			return parte{}, pedido("La configuración de la IA del respaldo no es válida: %v.", err)
		}
		p.detalle = cantidad(len(c.Prompts), "prompt", "prompts")
		if l.man.IAConClaves {
			p.detalle += ", " + cantidad(len(c.Claves), "clave", "claves")
		} else {
			p.detalle += ", sin claves"
		}
		if aplicar {
			if s.ia == nil {
				return parte{}, conflicto("Este celular no tiene «%s».", p.nombre)
			}
			p.aplicar = func() (func() error, error) {
				anterior := s.ia.ConfigCompleta()
				if err := s.ia.ReemplazarConfig(c, conservar); err != nil {
					return nil, err
				}
				return func() error { return s.ia.ReemplazarConfig(anterior, false) }, nil
			}
		}

	case ParteAyuda:
		datos, err := l.leer("ayuda/ayuda.json")
		if err != nil {
			return parte{}, err
		}
		c, err := ayuda.Decodificar(datos)
		if err != nil {
			return parte{}, pedido("La configuración de .ayuda del respaldo no es válida: %v.", err)
		}
		if aplicar {
			if s.ayuda == nil {
				return parte{}, conflicto("Este celular no tiene «%s».", p.nombre)
			}
			if err := s.ayuda.ErrorCarga(); err != nil {
				return parte{}, conflicto("Antes de importar, arreglá el archivo ayuda.json de este celular (%v).", err)
			}
			p.aplicar = func() (func() error, error) {
				anterior := s.ayuda.Config()
				if err := s.ayuda.Guardar(c); err != nil {
					return nil, err
				}
				return func() error { return s.ayuda.Guardar(anterior) }, nil
			}
		}

	case ParteJuegos:
		datos, err := l.leer("juegos/ajustes.json")
		if err != nil {
			return parte{}, err
		}
		if err := juegos.ValidarAjustesJSON(datos); err != nil {
			return parte{}, pedido("Los ajustes de juegos del respaldo no son válidos: %v.", err)
		}
		if aplicar {
			if s.juegos == nil {
				return parte{}, conflicto("Este celular no tiene «%s».", p.nombre)
			}
			p.aplicar = func() (func() error, error) {
				anterior, err := s.juegos.AjustesJSON()
				if err != nil {
					return nil, err
				}
				if err := s.juegos.PonerAjustesJSON(datos); err != nil {
					return nil, err
				}
				return func() error { return s.juegos.PonerAjustesJSON(anterior) }, nil
			}
		}

	case ParteEconomia:
		datos, err := l.leer("juegos/economia.json")
		if err != nil {
			return parte{}, err
		}
		if err := juegos.ValidarEconomiaJSON(datos); err != nil {
			return parte{}, pedido("La economía del respaldo no es válida: %v.", err)
		}
		if aplicar {
			if s.juegos == nil {
				return parte{}, conflicto("Este celular no tiene «%s».", p.nombre)
			}
			p.aplicar = func() (func() error, error) {
				anterior, err := s.juegos.EconomiaJSON()
				if err != nil {
					return nil, err
				}
				if err := s.juegos.PonerEconomiaJSON(datos); err != nil {
					return nil, err
				}
				return func() error { return s.juegos.PonerEconomiaJSON(anterior) }, nil
			}
		}

	case ParteRAG:
		archivos, err := leerRAGDelRespaldo(l)
		if err != nil {
			return parte{}, err
		}
		n, err := revisarRAG(archivos)
		if err != nil {
			return parte{}, err
		}
		p.detalle = cantidad(n, "fuente", "fuentes")
		if aplicar {
			if s.rag == nil {
				return parte{}, conflicto("Este celular no tiene «%s».", p.nombre)
			}
			p.aplicar = func() (func() error, error) {
				anterior, err := s.exportarRAG()
				if err != nil {
					return nil, err
				}
				if err := s.rag.ImportarRespaldo(archivos); err != nil {
					return nil, fmt.Errorf("mis notas: %w", err)
				}
				return func() error { return s.rag.ImportarRespaldo(anterior) }, nil
			}
		}

	case ParteRecordatorios:
		if err := s.parteRecordatorios(&p, l, aplicar); err != nil {
			return parte{}, err
		}

	case PartePropios:
		im, err := propios.Preparar(filepath.Join(l.dir, "propios"))
		if err != nil {
			return parte{}, pedido("Los comandos propios del respaldo no son válidos: %v", err)
		}
		p.detalle = cantidad(im.Comandos, "comando", "comandos") + ", " + cantidad(im.Archivos, "archivo", "archivos")
		if aplicar {
			if s.propios == nil {
				return parte{}, conflicto("Este celular no tiene «%s».", p.nombre)
			}
			p.limpiar = im.Descartar
			p.aplicar = func() (func() error, error) {
				return s.propios.Aplicar(im)
			}
		}
	}
	return p, nil
}
