package tunnel

import (
	"context"
	"errors"
)

// SSH expone el puerto vía localhost.run con el cliente ssh del sistema
// (solo respaldo). La implementación completa llega en H4.
type SSH struct {
	Binary string
}

// Mode implementa Tunnel.
func (s *SSH) Mode() string { return "ssh" }

// Run implementa Tunnel.
func (s *SSH) Run(ctx context.Context, localPort int, events chan<- Event) error {
	return errors.New("modo ssh pendiente de implementar (hito H4)")
}
