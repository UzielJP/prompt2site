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
