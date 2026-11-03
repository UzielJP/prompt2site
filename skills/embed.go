package skills

import _ "embed"

// PublishSkill contiene el archivo SKILL.md de selfhost-publish embebido
// directamente en el binario.
//
//go:embed selfhost-publish/SKILL.md
var PublishSkill []byte

