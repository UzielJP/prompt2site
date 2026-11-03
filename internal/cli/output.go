package cli

import "encoding/json"

// outputJSON imprime v como JSON estable (indentado para lectura humana).
func (c *ctx) outputJSON(v any) error {
	enc := json.NewEncoder(c.out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
