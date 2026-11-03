# H5: Skill, instaladores y documentación

Ejecutá el hito H5 de PLAN.md (secciones 9 y 10).

Implementá:
- skills/selfhost-publish/SKILL.md a partir del borrador de la sección 10, mejorándolo si hace falta, y `selfhost install-skill [--project <carpeta>]` (copia la skill a los directorios de los agentes detectados; con --project escribe un AGENTS.md en esa carpeta). Verificá las rutas reales donde cada agente busca skills antes de escribirlas.
- .goreleaser.yaml para binarios por SO/arquitectura, install.sh e install.ps1.
- README en español e inglés: instalación en 3 pasos, aviso de uso aceptable, descargo de garantía, aclaración de que `quick` es solo para pruebas, y que el proyecto no opera ningún hosting ni relay.
- Guía de prueba end-to-end para que yo la corra con al menos dos agentes reales (Claude Code y Codex CLI) sobre una carpeta de contenido mixto y sobre un juego WASM con threads.

No publiques ninguna release ni subas nada: dejalo listo y decime los comandos.
