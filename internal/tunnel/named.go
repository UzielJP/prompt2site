package tunnel

import (
	"context"
	"errors"
)

// Named expone el puerto con un túnel nombrado de Cloudflare (URL estable).
// La implementación completa llega en H4.
type Named struct {
	Binary    string
	Token     string
	PublicURL string
}

// Mode implementa Tunnel.
func (n *Named) Mode() string { return "named" }

// Run implementa Tunnel.
func (n *Named) Run(ctx context.Context, localPort int, events chan<- Event) error {
	return errors.New("modo named pendiente de implementar (hito H4)")
}
