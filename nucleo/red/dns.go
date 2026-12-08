// Package red ajusta la resolución DNS cuando el núcleo corre en Android.
package red

import (
	"context"
	"net"
	"runtime"
	"time"
)

// Servidores DNS públicos a los que se habla directamente.
var servidoresDNS = []string{"8.8.8.8:53", "1.1.1.1:53"}

// Configurar deja net.DefaultResolver en modo Go puro con servidores fijos.
//
// En Android el resolvedor de Go no encuentra /etc/resolv.conf y cae en
// 127.0.0.1:53, que no responde. Como el http.Transport por defecto (y por tanto
// el cliente HTTP y el websocket de whatsmeow) usa net.DefaultResolver cuando
// no tiene uno propio, basta con cambiarlo aquí, antes de conectar.
// En otros sistemas no hace nada.
func Configurar() {
	if runtime.GOOS != "android" {
		return
	}
	net.DefaultResolver = &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, red, _ string) (net.Conn, error) {
			// Se ignora la dirección que pide el resolvedor y se prueba
			// cada servidor público en orden (udp o tcp según pida Go).
			d := net.Dialer{Timeout: 5 * time.Second}
			var ultimo error
			for _, servidor := range servidoresDNS {
				conn, err := d.DialContext(ctx, red, servidor)
				if err == nil {
					return conn, nil
				}
				ultimo = err
			}
			return nil, ultimo
		},
	}
}
