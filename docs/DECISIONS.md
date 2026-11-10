# Decisiones

Decisiones tomadas durante la implementación. Regla (PLAN.md): ante dudas
menores, decidir y registrar acá.

## H0

- **Módulo Go: `prompt2site`** (aún no hay URL de repositorio; no se inventa una).
- **Stdlib únicamente**: sin dependencias externas en la v1 (más fácil de
  auditar, compilar y mantener; binario pequeño).
- **Códigos de salida**: 0 éxito, 1 error, 2 requiere confirmación (plan §4).
- **Idioma de la interfaz**: mensajes de la CLI en español (usuario objetivo);
  identificadores y comentarios de código en inglés con explicaciones en
  español.
- **Go portable para el desarrollo local**: Go no estaba instalado; se bajó
  el zip oficial de go.dev (sha256 verificado contra go.dev/dl/?mode=json)
  a `%USERPROFILE%\sdk\go`, sin requerir permisos de administrador.

## H1

- **Referrer-Policy: `no-referrer`** como valor por defecto (el plan nombra
  la cabecera pero no el valor; es el más restrictivo y razonable).
- **Tamaño máximo por archivo: 64 MiB** por defecto; configurable con
  `--max-file-size`.
- **Escáner de secretos**: solo archivos de texto ≤ 1 MiB (los binarios se
  detectan por byte NUL y se saltean); incluye un patrón genérico de
  asignación (`clave = valor`) para secretos no estándar. Los hallazgos
  bloquean salvo `--allow-secrets`.
- **Los `.env*` y demás dotfiles nunca se copian** (regla de exclusión); el
  escáner igualmente los informa como aviso si existen en `site/`. No
  bloquean porque jamás se publican.
- **La config de `.prompt2site.json` se lee del source en `publish`** y se pasa
  al servidor en memoria: el archivo queda excluido de la release y el
  servidor nunca lo sirve.
- **Swap atómico con renombrado** (`current` → `r-<fecha>`, staging →
  `current`) en lugar de symlinks, que en Windows requieren privilegios.
- **Retención: últimas 3 releases** archivadas (`r-*`).
- **Estado en H1**: el directorio de releases ya vive bajo el directorio de
  estado (`state.Dir()`); el `state.json` completo llega en H3.

## H2

- **[V] Checksums de cloudflared**: Cloudflare publica los SHA256 en las
  notas de cada release de GitHub (formato `<asset>: <sha256>`, sección
  "SHA256 Checksums"; verificado el 2026-11-03 en la release 2026.10.7).
  La descarga consulta la API oficial de releases y verifica contra esas
  notas; sin checksum publicado se rechaza la descarga.
- **[V] Flag `--protocol`**: verificado con el binario real 2026.10.7
  (descargado y con checksum verificado). No aparece en `--help` (flag
  oculto), pero se acepta: un flag inventado da "flag provided but not
  defined" y `--protocol http2` no. Corroborado por el commit TUN-6938 de
  cloudflared y la opción `services.cloudflared.tunnels.<name>.protocol` de
  nixpkgs (valores: auto, http2, h2mux, quic). quick.go intenta QUIC y, si
  el proceso muere sin URL, reintenta con http2.
- **[V] `--no-autoupdate`**: verificado con `--help` del binario real.
- **[V] `--token` y `--token-file`**: verificados con `--help` (H4 usa
  `--token-file` para no exponer el token en la línea de comandos).
- **No hay asset windows-arm64** en las releases (verificado en 2026.10.7):
  esa plataforma recibe un error claro que indica instalación manual.
- **cloudflared se descarga a `<estado>/bin`** y se busca primero en el PATH
  y luego en ese cache.
- **Readiness**: quick.go sondea la URL pública hasta 60 s y emite
  `EventReady`; el supervisor también la verifica en cada ciclo.
- **Prueba manual con el binario real** (sin red en tests): `prompt2site doctor
  --fix` descarga cloudflared verificado; la exposición real se prueba con
  `prompt2site publish <carpeta> --yes` (pide confirmación antes) una vez que
  H3 conecta el túnel a `publish`.

## H3

- **Demonio**: API HTTP solo en 127.0.0.1 con token aleatorio (32 hex) en
  `daemon.json` (0600); la CLI lo lanza despegado (sin consola en Windows) y
  habla por `X-Prompt2site-Token`. Nunca se loguea el token.
- **Puerto del demonio**: efímero (0), se persiste en `daemon.json`.
- **Un solo demonio**: si `daemon.json` está vivo, el segundo arranque se
  rechaza.
- **Huérfanos**: se matan por PID con el árbol completo (taskkill /T /F en
  Windows —documentado por Microsoft—, kill del grupo de procesos en Unix);
  por nombre solo se detecta otro demonio propio (no se matan cloudflared
  ajenos).
- **Reconciliación**: los sitios con `status: running` se relanzan al
  arrancar; al cerrar el demonio NO se cambia el estado, así los sitios
  vuelven solos (autostart/reinicio).
- **Parámetros del supervisor**: los valores de PLAN.md §7 (20 s, 3 s/8 s,
  3 reinicios en 5 min, 3 fallos públicos, 60 s esperando URL, backoff
  5 s × 2^n tope 5 min, jitter ±20 %). Detección de suspensión: salto de
  reloj > 1 min → chequeo inmediato + reinicio del túnel.
- **Respaldo**: tras N=3 fallos de túnel se rota al modo siguiente del orden
  configurable (por defecto quick→ssh, named→ssh); si es el último modo se
  sigue reintentando con backoff.
- **Puerto del sitio**: se asigna al publicar y se conserva en las
  republicaciones; el servidor se reinicia en el mismo puerto.
- **Logs**: anillo de 500 eventos por sitio en memoria + archivo JSONL en
  `<estado>/logs/`; nunca incluyen tokens.
- **`stop`**: marca el sitio `stopped` (no vuelve en la reconciliación);
  el cierre del demonio no cambia estados.

## H4

- **`named` con `--token-file`**: para no exponer el token del túnel en la
  línea de comandos ni en la tabla de procesos del sistema (`ps` / Process
  Explorer), `named.go` escribe el token en un archivo temporal con permisos
  `0600` que se pasa mediante `--token-file` a `cloudflared tunnel run` y se
  elimina inmediatamente al terminar.
- **Puerto fijo obligatorio en `named`**: el panel de Cloudflare Zero Trust
  requiere mapear `hostname -> http://127.0.0.1:PUERTO`, por lo que `publish`
  en modo `named` exige `--port` explícito y `--public-url`.
- **`ssh` (localhost.run) como respaldo**: utiliza el binario nativo `ssh` con
  flags `-o StrictHostKeyChecking=accept-new` y `-o ServerAliveInterval=30`.
  Se parsea la URL `https://*.lhr.life` desde stdout. Si el servicio rota el
  dominio tras unas horas, se emite un nuevo `EventURLReady` que el supervisor
  trata como reconexión y actualiza `state.json`.
- **Orden de respaldo configurable**: cada sitio almacena su lista de modos
  (`FallbackModes`, por defecto `quick,ssh` o `named,ssh`), y el supervisor
  avanza de modo tras N=3 fallos consecutivos en el túnel.
- **Guía paso a paso**: se documentó todo el flujo en `docs/NAMED-TUNNEL.md`.

## H5

- **Skill embebida en el binario**: `skills/prompt2site-publish/SKILL.md` se
  empaqueta directamente en el ejecutable usando `//go:embed` en el paquete
  `skills`. De esta forma, el comando `prompt2site install-skill` es completamente
  autónomo y puede instalar la skill en cualquier equipo a partir únicamente
  del binario compilado.
- **Detección inteligente de agentes**: `install-skill` inspecciona el home del
  usuario buscando carpetas de configuración activas de Claude Code (`.claude`),
  Codex CLI (`.codex`), Gemini CLI (`.gemini`), Cursor (`.cursor`) o agentes
  estándar (`.agents`). Si no detecta ninguna en particular, instala por defecto
  en `.claude` y `.agents`.
- **Modo `--project`**: cuando se invoca sobre un proyecto, genera un `AGENTS.md`
  en la raíz con instrucciones claras y copia la skill en las rutas locales
  del proyecto (`.agents/skills/` y `.claude/skills/`).
- **Empaquetado multiplataforma**: `.goreleaser.yaml` genera binarios para
  Linux, macOS y Windows en arquitecturas amd64 y arm64, con checksums SHA256.
- **Instaladores `install.sh` e `install.ps1`**: soportan instalación en un solo
  paso desde la terminal o compilación directa si se ejecutan desde el código
  fuente.
- **Documentación bilingüe y guía E2E**: se documentó la instalación en 3 pasos,
  las políticas de uso y descargos en `README.md` (es) y `README.en.md` (en),
  y la guía de prueba con agentes reales en `docs/E2E-TESTING.md`.

## Paso 0 — Templates + MCP (Preparación)

- **Motor de templates + MCP**: se implementa como extensión del binario existente, no como repo separado.
- **Templates embebidos**: con `go:embed` en el binario.
- **Protocolo MCP**: usa protocolo stdio JSON-RPC 2.0 (estándar MCP SDK-less, solo stdlib).
- **5 templates iniciales**: `file-gallery`, `photo-wall`, `landing`, `docs`, `wasm-games`.

## Paso 1 — Contrato `content.json` + Paquete `internal/inspect`

- **Validación estricta de `content.json`**: se utiliza `json.Decoder.DisallowUnknownFields()` al igual que en `.prompt2site.json`. Los metadatos adicionales de cada archivo (`size`, `extension`, rutas auxiliares) se alojan dentro del mapa libre `items[].extra`.
- **Exclusión de `site/` en `inspect`**: además de `.git/`, `node_modules/`, dotfiles y symlinks, `inspect` ignora la carpeta `site/` en la raíz inspeccionada para evitar auto-inspeccionar salidas previas de `scaffold`.
- **Rutas multiplataforma**: todas las rutas relativas en `Result.Items` y `Content.Items` se normalizan con `filepath.ToSlash()` para garantizar compatibilidad en Windows, Linux y macOS.

## Paso 2 — Templates embebidos + Paquete `internal/templates`

- **Embed en la raíz de `templates/`**: dado que Go no admite `..` en directivas `//go:embed`, se colocó `templates/embed.go` en la carpeta raíz `templates/` (siguiendo el mismo patrón de `skills/embed.go`) y `internal/templates` consume dicho `embed.FS`.
- **Combinación con `_shared/` via `fs.FS`**: `templates.Files(name)` devuelve un `overlayFS` que unifica los archivos del template con `_shared/reset.css` y `_shared/utils.js`.
- **Parser Markdown y utilidades compartidas**: `_shared/utils.js` incluye carga de `content.json`, conmutación de tema (`prefers-color-scheme` + toggle manual persistido) y un parser Markdown vanilla libre de dependencias externas.

## Paso 3 — Scaffold: de carpeta → `site/`

- **Subcarpetas de assets**: `scaffold.Run` copia los archivos del usuario sin tocar los originales fuera de `site/`, ubicándolos en `site/games/` para `wasm-games` y en `site/assets/` para el resto de los templates.
- **Validador post-scaffold (`scaffold.Validate`)**: verifica la existencia y validez de `index.html`, `content.json` y `.prompt2site.json`, comprueba que cada `item.entry` e `item.thumb` exista dentro de `site/` (sin traversal `..`), y escanea atributos `src`/`href` locales en `index.html`.
- **Warnings de discrepancia**: si el usuario fuerza un template que no coincide con los tipos de archivo detectados (p. ej. `--template wasm-games` sin `.wasm`), se emite un warning informativo sin bloquear la ejecución.

## Paso 4 — Servidor MCP (`internal/mcp`)

- **Transporte stdio JSON-RPC 2.0 puro**: se implementó el servidor MCP usando `bufio.Reader` y `encoding/json` sobre `stdin`/`stdout`, con logs de diagnóstico hacia `stderr`, sin ningún SDK externo.
- **Confirmación humana en `publish_site`**: cuando `confirm` es `false` u omitido, `publish_site` ejecuta únicamente la preparación de la release local y devuelve el resumen (`requiresConfirmation: true`, `published: false`). Solo con `confirm: true` contacta al demonio y expone el sitio.
- **6 tools expuestas**: `inspect_directory`, `list_templates`, `scaffold_site`, `publish_site`, `site_status` y `stop_site`.

## Paso 5 y Paso 6 — Skill `prompt2site-make-page` y Documentación

- **Instalación conjunta de skills**: `prompt2site install-skill` instala tanto `prompt2site-publish` como la nueva `prompt2site-make-page` en los agentes detectados, dando prioridad imperativa al uso de templates sobre la generación libre de HTML.
- **Documentación dedicada**: se documentó el contrato `content.json` y el catálogo de templates en `docs/TEMPLATES.md`, y la especificación de tools y clientes MCP en `docs/MCP.md`.

## Unificación de identidad bajo `prompt2site`

- **Nombre único de extremo a extremo**: el módulo Go, el binario CLI (`cmd/prompt2site`), el archivo de configuración por sitio (`.prompt2site.json`), las skills (`prompt2site-publish` y `prompt2site-make-page`), el servidor MCP y los instaladores se unificaron bajo el nombre `prompt2site` para coincidir con el repositorio `UzielJP/prompt2site`.

