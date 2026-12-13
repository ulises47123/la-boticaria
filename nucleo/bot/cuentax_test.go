package bot

import (
	"encoding/json"
	"errors"
	"testing"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"laboticaria/nucleo/descargas"
)

func TestCuentaXPorDefectoYDecodificar(t *testing.T) {
	if d := CuentaXPorDefecto(); d.Quien != QuienAdmins || !d.VxTwitter || d.SensibleGrupos {
		t.Errorf("por defecto = %+v", d)
	}
	c, err := DecodificarConfig([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if c.CuentaX != CuentaXPorDefecto() {
		t.Errorf("sin cuenta_x, CuentaX = %+v", c.CuentaX)
	}
	c, err = DecodificarConfig([]byte(`{"cuenta_x":{"quien":"todos","vxtwitter":false,"sensible_grupos":true}}`))
	if err != nil {
		t.Fatal(err)
	}
	if c.CuentaX != (CuentaX{Quien: QuienTodos, VxTwitter: false, SensibleGrupos: true}) {
		t.Errorf("CuentaX leído = %+v", c.CuentaX)
	}
}

func TestValidarCuentaX(t *testing.T) {
	if _, err := validarCuentaX(CuentaX{Quien: "nadie"}); err == nil {
		t.Error("quien inválido debe dar error")
	}
	c, err := validarCuentaX(CuentaX{})
	if err != nil || c.Quien != QuienAdmins {
		t.Errorf("quien vacío debe quedar en admins: %+v, %v", c, err)
	}
}

func TestCambiarAjustesCuentaX(t *testing.T) {
	b := nuevoBot(&grabador{}, nil)
	quien := "nadie"
	if _, err := b.CambiarAjustesCuentaX(CambioCuentaX{Quien: &quien}); err == nil {
		t.Error("un valor inválido de quien no se acepta")
	}
	todos := QuienTodos
	vx := false
	nuevo, err := b.CambiarAjustesCuentaX(CambioCuentaX{Quien: &todos, VxTwitter: &vx})
	if err != nil {
		t.Fatal(err)
	}
	if nuevo.Quien != QuienTodos || nuevo.VxTwitter || nuevo.SensibleGrupos {
		t.Errorf("cambio parcial = %+v", nuevo)
	}
	if b.AjustesCuentaX() != nuevo {
		t.Error("AjustesCuentaX debe devolver lo que se guardó")
	}
}

func TestBloqueaSensibleSoloEnGrupos(t *testing.T) {
	b := nuevoBot(&grabador{}, nil)
	grupo := &events.Message{Info: types.MessageInfo{IsGroup: true}}
	privado := &events.Message{Info: types.MessageInfo{}}
	sensible := &descargas.Resultado{Sensible: true}
	normal := &descargas.Resultado{}

	if !b.bloqueaSensible(grupo, sensible) {
		t.Error("sensible en grupo con la opción apagada debe bloquearse")
	}
	if b.bloqueaSensible(privado, sensible) {
		t.Error("en un chat privado no se bloquea")
	}
	if b.bloqueaSensible(grupo, normal) {
		t.Error("contenido no sensible no se bloquea")
	}
	if _, err := b.CambiarAjustesCuentaX(CambioCuentaX{SensibleGrupos: boolPtr(true)}); err != nil {
		t.Fatal(err)
	}
	if b.bloqueaSensible(grupo, sensible) {
		t.Error("con sensible_grupos encendido no se bloquea")
	}
}

func TestPuedeCuentaXAdminsOTodos(t *testing.T) {
	b := nuevoBot(&grabador{}, nil)
	ajeno := types.NewJID("5490000000001", types.DefaultUserServer)
	mensaje := &events.Message{Info: types.MessageInfo{
		MessageSource: types.MessageSource{Sender: ajeno, Chat: ajeno, IsGroup: true},
	}}
	if b.puedeCuentaX(mensaje) {
		t.Error("con quien=admins, un no administrador no usa la cuenta")
	}
	propio := &events.Message{Info: types.MessageInfo{MessageSource: types.MessageSource{IsFromMe: true}}}
	if !b.puedeCuentaX(propio) {
		t.Error("el dueño (mensaje propio) sí usa la cuenta")
	}
	if _, err := b.CambiarAjustesCuentaX(CambioCuentaX{Quien: strPtr(QuienTodos)}); err != nil {
		t.Fatal(err)
	}
	if !b.puedeCuentaX(mensaje) {
		t.Error("con quien=todos cualquiera usa la cuenta")
	}
}

func TestErrorDescargaXCambiaSoloElQuePideSesion(t *testing.T) {
	err := errorDescargaX(descargas.ErrorUsuario{Texto: "x", PideSesionX: true})
	var eu descargas.ErrorUsuario
	if !errors.As(err, &eu) || eu.Texto != textoPideSesionX {
		t.Errorf("error = %v, se esperaba el texto de sesión", err)
	}
	otro := descargas.ErrorUsuario{Texto: "otro"}
	if got := errorDescargaX(otro); got != error(otro) {
		t.Errorf("los demás errores pasan tal cual: %v", got)
	}
}

func TestConfigGuardaCuentaXEnJSON(t *testing.T) {
	datos, err := json.Marshal(CuentaXPorDefecto())
	if err != nil {
		t.Fatal(err)
	}
	if string(datos) != `{"quien":"admins","vxtwitter":true,"sensible_grupos":false}` {
		t.Errorf("JSON = %s", datos)
	}
}

func strPtr(v string) *string { return &v }
