// Package tunnel define la interfaz Tunnel y sus implementaciones: quick
// (Quick Tunnels de Cloudflare, URL temporal), named (túneles nombrados con
// URL estable) y ssh (localhost.run, solo respaldo).
package tunnel

import "context"

// Event informa el ciclo de vida de un túnel.
type Event struct {
	Type EventType
	URL  string
	PID  int // PID del proceso del túnel (para el estado)
	Err  error
}

// EventType distingue los eventos de un túnel.
type EventType int

const (
	// EventURLReady: el túnel ya conoce su URL pública (puede tardar en
	// responder; el supervisor también la verifica).
	EventURLReady EventType = iota
	// EventReady: la URL pública resolvió y respondió.
	EventReady
	// EventExit: el proceso del túnel terminó.
	EventExit
)

// Tunnel expone un puerto local a internet. Run bloquea hasta que ctx se
// cancela o el proceso del túnel termina; los eventos informan la URL.
type Tunnel interface {
	Run(ctx context.Context, localPort int, events chan<- Event) error
	Mode() string
}
