// Package templates contiene los archivos estáticos de los templates embebidos
// en el binario de prompt2site.
package templates

import "embed"

// FS expone el árbol completo de templates (_shared y cada template).
//
//go:embed all:_shared all:file-gallery all:photo-wall all:landing all:docs all:wasm-games
var FS embed.FS
