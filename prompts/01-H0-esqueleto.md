# H0: Esqueleto

Ejecutá el hito H0 de PLAN.md (sección 9).

Hacé:
- Módulo Go, estructura de directorios de la sección 5 (paquetes vacíos con su doc.go).
- CLI con todos los subcomandos de la sección 4 como stubs: publish, status, logs, stop, autostart, doctor, install-skill, daemon. Todos aceptan --json y respetan los códigos de salida 0/1/2.
- CI en GitHub Actions: build + tests en Windows, macOS y Linux.
- LICENSE (AGPL-3.0), NOTICE, README inicial, AGENTS.md, CLAUDE.md (solo "@AGENTS.md") y GEMINI.md (puntero a AGENTS.md).
- docs/PROGRESS.md, docs/DECISIONS.md y docs/BLOCKERS.md creados.

Criterio de salida: `go build ./...` genera el binario, `selfhost --help` lista todos los comandos, y los tests/vet/fmt pasan.
No implementes lógica real todavía.
