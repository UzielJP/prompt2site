package skills

import _ "embed"

// PublishSkill contiene el archivo SKILL.md de selfhost-publish embebido
// directamente en el binario.
//
//go:embed selfhost-publish/SKILL.md
var PublishSkill []byte

// MakePageSkill contiene el archivo SKILL.md de selfhost-make-page embebido
// directamente en el binario.
//
//go:embed selfhost-make-page/SKILL.md
var MakePageSkill []byte
