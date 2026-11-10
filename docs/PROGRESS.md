# Progreso

| Hito | Estado | Resumen |
|---|---|---|
| H0: Esqueleto | ✅ | Módulo Go 1.27, CLI con 8 subcomandos (stubs), CI en 3 SO, licencias, docs base. |
| H1: Servidor + release | ✅ | server seguro (traversal/symlinks/MIME/Range/ETag/SPA/cleanUrls/cabeceras), release (exclusiones, escáner, swap + 3), publish local con códigos 0/1/2. |
| H2: Túnel quick + doctor | ✅ | Interfaz Tunnel, quick.go (URL + fallback QUIC→http2), binary.go (descarga oficial verificada), doctor --fix. Flags verificados con binario real. |
| H3: Demonio + supervisor + autostart | ✅ | API local con token, state.json 0600, supervisor §7 (tests con reloj falso), reconciliación, status/logs/stop, autostart 3 SO, matado de árboles. |
| H4: named y ssh | ✅ | named con --token-file 0600 y puerto fijo, ssh (localhost.run) con detección de cambio de dominio, orden de respaldo configurable, docs/NAMED-TUNNEL.md. |
| H5: Skill, instaladores y docs | ✅ | skills/selfhost-publish/SKILL.md embebida, selfhost install-skill [--project], .goreleaser.yaml, install.sh/install.ps1, READMEs (es/en), docs/E2E-TESTING.md. |
| Auditoría final (sección 11) | ✅ | Informe completo contra criterios de aceptación y restricciones de la sección 13. |
| Paso 0: Preparación (Templates + MCP) | ✅ | Rama `feature/templates-and-mcp` creada, decisiones de arquitectura registradas, tests y linter base en verde. |
| Paso 1: Contrato `content.json` + `internal/inspect` | ✅ | Esquema estricto de `content.json`, paquete `internal/inspect` con heurísticas deterministas, subcomando `selfhost inspect [--json]` y tests unitarios. |
| Paso 2: Templates embebidos + `internal/templates` | ✅ | 5 templates HTML5/CSS/JS vanilla (`file-gallery`, `photo-wall`, `landing`, `docs`, `wasm-games`) + `_shared/`, embebidos con `go:embed` y expuestos por `internal/templates`. |
| Paso 3: Scaffold (`internal/scaffold`) | ✅ | Generación completa de `site/` (template + assets + `content.json` + `.selfhost.json`), validador post-scaffold, subcomando `selfhost scaffold` y tests de integración con `publish`. |
| Paso 4: Servidor MCP (`internal/mcp`) | ✅ | Servidor MCP stdio JSON-RPC 2.0 (`selfhost mcp-serve`) con 6 tools (`inspect_directory`, `list_templates`, `scaffold_site`, `publish_site`, `site_status`, `stop_site`) y tests de protocolo. |
| Paso 5: Skill `selfhost-make-page` | ✅ | Creación de `skills/selfhost-make-page/SKILL.md`, actualización de `selfhost-publish`, `install-skill` y `usage()` en CLI. |
| Paso 6: Documentación y cierre | ✅ | Creación de `docs/TEMPLATES.md` y `docs/MCP.md`, actualización de `README.md` y `README.en.md`, verificación completa (`go vet`, `gofmt`, `go test`) y merge a `main`. |






