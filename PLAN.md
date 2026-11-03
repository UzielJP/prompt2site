# PLAN: `selfhost`, publicar una carpeta desde tu PC con ayuda de un agente de IA

> **Instrucción para el agente:** leé este documento completo y ejecutalo hito por hito (H0 a H5) sin pedir confirmación entre hitos. Ante dudas menores, decidí y anotalo en `docs/DECISIONS.md`. Si algo te bloquea después de dos intentos, anotalo en `docs/BLOCKERS.md` y seguí. No inventes flags ni URLs: verificalos con `--help` y la documentación oficial.

Marcas: **[V]** = verificado en documentación pública. **[?]** = a verificar antes de apoyarte en ello.

---

## 1. Qué es (y qué no es)

**Es:** un repo open source con **un solo binario** (`selfhost`) y **una skill** para agentes de IA.

- El usuario ya usa un agente (Claude Code, Codex CLI, Gemini CLI, Cursor, etc.). Abre su carpeta y dice: *"hacé la página con todo lo que hay acá y publicala"*.
- El agente lee la skill, arma el sitio, y ejecuta `selfhost publish`.
- `selfhost` sirve el sitio desde la PC del usuario, lo expone con un túnel y **lo mantiene vivo** (reinicia el servidor y el túnel, y vuelve a levantar todo después de reiniciar la PC).

**No es:** un cliente de escritorio, un fork de Dyad/bolt.diy, un servicio de hosting, ni un relay. **No hay interfaz gráfica en la v1.** El agente es la interfaz.

**Por qué este camino:** el cliente (chat, selector de IA, login con el plan) ya lo resuelven los agentes existentes. Lo único que nadie te da hecho es *publicar y sostener* el sitio. Los agentes leen archivos de instrucciones (`AGENTS.md`, `CLAUDE.md`, `GEMINI.md`) [V] y el estándar abierto de Skills (`SKILL.md`) funciona en Claude Code, Codex CLI, Gemini CLI y muchas otras herramientas [V].

---

## 2. Decisiones cerradas

| Tema | Decisión |
|---|---|
| Lenguaje | **Go**: un binario estático, sin runtime, compila para Windows/macOS/Linux, buen manejo de procesos hijos. (Si preferís Node/TypeScript, es válido, pero exige Node instalado.) |
| Forma | Un binario con subcomandos. Un **demonio** de usuario (sin permisos de administrador) y una **CLI** que le habla por HTTP local con token. |
| Agentes | **Skill + AGENTS.md**. Sin MCP en la v1 (los agentes ya ejecutan comandos de shell). |
| Túneles | `quick`, `named` y `ssh` detrás de una interfaz `Tunnel`. Ver sección 3. |
| Qué se sirve | Una **copia congelada** (release) de la carpeta `site/`, nunca la carpeta original. |
| Dónde escribe la IA | En **`<carpeta>/site/`**. Nunca modifica ni borra el contenido original. |
| Estado | `~/.selfhost/` (en Windows, el directorio de configuración del usuario). Archivo `state.json` con permisos restrictivos. |
| Telemetría | **Ninguna.** |
| Licencia | **AGPL-3.0**. |

---

## 3. Túneles: lo verificado y lo que implica

- **Cloudflare Quick Tunnel** (`cloudflared tunnel --url ...`): sin cuenta y con URL aleatoria, pero Cloudflare lo describe **solo para pruebas y desarrollo, no para un sitio en producción** [V]. Límite de **200 solicitudes simultáneas** (responde 429) y **no soporta Server-Sent Events** [V]. Sin garantía de disponibilidad [V]. Usa una conexión saliente QUIC por UDP 7844 [V]; si una red lo bloquea, probar `--protocol http2` [?].
- **Cloudflare Named Tunnel**: lo que Cloudflare recomienda para producción [V]; con cuenta gratuita y un dominio en Cloudflare, la URL es **estable**. Requiere que el servicio local tenga un **puerto fijo**, porque el mapeo hostname→servicio se configura en el panel [?].
- **localhost.run (gratis)**: sin instalación (solo `ssh`), pero el dominio **cambia tras unas horas**, hay un **máximo de solicitudes** antes de bloquearlo y un **límite de velocidad** [V]. Sirve solo de **respaldo**.
- **ngrok (gratis)**: un dominio de desarrollo fijo, **1 GB/mes** de salida y página intermedia de aviso para los visitantes [V]. **Descartado** como opción por defecto.
- **Tailscale Funnel**: URL estable `*.ts.net`, solo puertos 443/8443/10000, solo TLS y **límites de ancho de banda no configurables** [V]; el plan gratuito es para uso no comercial [V]. Candidato para la v1.1.

**Implicaciones de diseño:**
1. **`quick` es el modo "demo"**: cero configuración, URL temporal. La CLI lo dice claro cada vez que se usa, y el README no lo vende como hosting permanente.
2. **`named` es el modo "real"**: URL estable con dominio propio. `selfhost` guía la configuración, no la automatiza.
3. **`ssh` es el respaldo** si `cloudflared` falla o no está disponible.
4. La rotación de URL protege la **disponibilidad** cuando un túnel muere; no es una herramienta contra ataques. La IP real del usuario no queda expuesta por el túnel.

---

## 4. Contrato de comandos

Todos aceptan `--json` (salida estable y parseable por el agente). Códigos de salida: `0` éxito, `1` error, `2` requiere confirmación.

| Comando | Qué hace |
|---|---|
| `selfhost publish <carpeta> [--name N] [--mode quick\|named\|ssh] [--port P] [--yes]` | Valida, escanea secretos, crea la release, arranca servidor y túnel, devuelve la URL. **Sin `--yes`, muestra el resumen de lo que se expondrá y sale con código 2.** Si el sitio ya existe, hace el swap atómico de release (así se actualiza). |
| `selfhost status [--json]` | Estado de todos los sitios: URL, modo, salud, última recuperación. |
| `selfhost logs <sitio>` | Últimos eventos (servidor, túnel, recuperaciones). |
| `selfhost stop <sitio>` / `stop --all` | Detiene y despublica. |
| `selfhost autostart on\|off` | Registra el demonio para iniciar con la sesión del usuario. |
| `selfhost doctor [--fix]` | Revisa `cloudflared`, `ssh`, puertos, permisos; con `--fix` descarga `cloudflared`. |
| `selfhost install-skill [--project <carpeta>]` | Copia la skill a los directorios de los agentes detectados; con `--project` escribe un `AGENTS.md` en esa carpeta. |
| `selfhost daemon` | Uso interno: proceso de larga vida. |

Se guardan las **últimas 3 releases** de cada sitio en disco (sin comando de rollback en la v1).

---

## 5. Arquitectura

```
selfhost (binario)
 ├─ CLI ──HTTP local + token──► daemon
 └─ daemon
     ├─ por cada sitio:
     │    ├─ servidor estático (127.0.0.1:puerto)
     │    ├─ proceso de túnel (cloudflared / ssh)
     │    └─ supervisor (salud + recuperación)
     └─ state.json  (sitios, puertos, modo, releases, PIDs)
```

Estructura del repo:
```
cmd/selfhost/main.go
internal/
  cli/            # subcomandos
  daemon/         # API local, ciclo de vida
  server/         # servidor estático seguro
  release/        # copia congelada + escaneo de secretos
  tunnel/         # interfaz + quick.go, named.go, ssh.go, binary.go
  supervisor/     # salud, backoff, rotación
  autostart/      # windows.go, darwin.go, linux.go
  state/
  doctor/
skills/selfhost-publish/SKILL.md
AGENTS.md         # instrucciones para contribuir al repo
CLAUDE.md         # contiene solo: @AGENTS.md
GEMINI.md         # puntero a AGENTS.md
docs/ LICENSE NOTICE README.md
install.sh install.ps1 .goreleaser.yaml
```

---

## 6. `.selfhost.json` (opcional, dentro de `site/`; la IA puede crearlo)

```json
{
  "version": 1,
  "spa": false,
  "cleanUrls": false,
  "headers": {
    "Cross-Origin-Opener-Policy": "same-origin",
    "Cross-Origin-Embedder-Policy": "require-corp"
  }
}
```
Todos los campos son opcionales. Este archivo **nunca se sirve**. Validar estrictamente; rechazar claves desconocidas con un mensaje claro.

---

## 7. Supervisor (por sitio)

```
cada 20 s:
  localOk  = GET http://127.0.0.1:PUERTO/   (timeout 3 s)
  publicOk = GET URL_PUBLICA                (timeout 8 s)
  si !localOk              -> reiniciar servidor (máx. 3 veces en 5 min)
  si localOk && !publicOk  -> fallos++ ; si fallos >= 3 -> reiniciarTunel()
reiniciarTunel():
  detener proceso; arrancar mismo modo; esperar hasta 60 s a que la URL pública responda
  (los hostnames nuevos pueden tardar en resolver)
  si falla N veces -> modo siguiente (quick -> ssh)
  backoff 5 s x 2^n, tope 5 min, con jitter
al obtener una URL nueva: registrar en state.json y mostrar en `status`/`logs`
```
- **Suspensión/reanudación:** detectar saltos grandes del reloj o fallos masivos al volver y forzar chequeo inmediato (los túneles casi siempre mueren al suspender).
- **Arranque del demonio:** leer `state.json`, matar procesos huérfanos por PID y nombre, relanzar los sitios activos.
- **Cierre limpio:** terminar el árbol de procesos hijos (en Windows, el árbol completo).

---

## 8. Seguridad (qué se expone a internet)

- Servidor solo en **127.0.0.1**; el único camino hacia afuera es el túnel.
- Se sirve **solo la release**. Al crearla se excluyen `node_modules`, `.git`, `.env*`, `.selfhost*`, dotfiles, y archivos que superen un tamaño límite configurable.
- Solo `GET`/`HEAD`; anti *path traversal* y anti symlinks (resolver con `EvalSymlinks` y verificar que queda dentro de la raíz); límites de conexiones y timeouts.
- Cabeceras por defecto: `X-Content-Type-Options: nosniff`, `Referrer-Policy`.
- **Escáner de secretos** antes de publicar (patrones de claves de API, `BEGIN PRIVATE KEY`, `.env` copiados): bloquea y muestra los hallazgos; solo se continúa con una bandera explícita.
- **Confirmación obligatoria** antes de la primera publicación de cada sitio (código de salida 2 sin `--yes`).
- Token de `named` en `state.json` con permisos `0600`; nunca en logs.
- API local del demonio: solo 127.0.0.1, con token aleatorio.
- `cloudflared` se descarga solo desde las releases oficiales de GitHub de Cloudflare y se verifica su checksum [?: confirmar cómo se publican].

---

## 9. Hitos

Cada hito termina con tests en verde, `go vet` y formato limpios, y `docs/PROGRESS.md` actualizado.

**H0: Esqueleto.** Módulo Go, estructura de directorios, CLI con subcomandos vacíos, `--json`, CI básico (build + tests en Windows, macOS y Linux), licencia AGPL-3.0, `NOTICE`, README inicial.

**H1: Servidor + release.** `server/` (rutas seguras, MIME incluyendo `application/wasm`, `Range`, ETag, SPA, `cleanUrls`, cabeceras desde `.selfhost.json`) y `release/` (copia congelada, exclusiones, escáner de secretos, swap atómico). Tests: traversal (`../`, `%2e%2e`, symlinks), dotfiles, MIME, Range, SPA, cabeceras, escáner. **Salida:** `selfhost publish` sirve una carpeta en local.

**H2: Túnel `quick` + `doctor`.** Interfaz `Tunnel`, `quick.go` (parsear la URL `*.trycloudflare.com` de la salida de `cloudflared`, esperar a que resuelva), `binary.go` (detección y descarga verificada), `doctor`. **Salida:** abro la URL pública desde el celular.

**H3: Demonio + supervisor + autostart.** API local, `state.json`, supervisor (sección 7), reconciliación al arrancar, limpieza de huérfanos, `autostart on|off`:
- Windows: tarea programada al iniciar sesión (`schtasks`) [?].
- macOS: LaunchAgent con `RunAtLoad` y `KeepAlive` [?].
- Linux: unidad `systemd --user` [?], con nota sobre `linger`.
Tests con un `Tunnel` simulado y reloj falso: caída del túnel, caída del servidor, rotación, backoff, reanudación, reconciliación, huérfanos. **Salida:** mato el proceso del túnel y se recupera solo; reinicio la sesión y el sitio vuelve.

**H4: `named` y `ssh`.** `named.go` (`cloudflared tunnel run --token ...`, puerto fijo, guía paso a paso en `docs/NAMED-TUNNEL.md`), `ssh.go` (localhost.run, detección de `ssh`, extraer la URL, tratar el cambio de dominio como reconexión). Orden de respaldo configurable. **Salida:** URL estable con dominio propio; si `cloudflared` falla, cae al respaldo.

**H5: Skill, instaladores y documentación.**
- `skills/selfhost-publish/SKILL.md` (borrador en la sección 10) y `install-skill`.
- `goreleaser` para binarios por SO/arquitectura; `install.sh` e `install.ps1`.
- README en español e inglés: instalación en 3 pasos, aviso de uso aceptable, descargo de garantía, **aclaración de que `quick` es para pruebas**, y que el proyecto no opera ningún servicio de hosting ni relay.
- Prueba de punta a punta con al menos dos agentes reales (por ejemplo Claude Code y Codex CLI) usando la skill sobre una carpeta de contenido mixto y sobre un juego WASM.

---

## 10. Borrador de la skill (`skills/selfhost-publish/SKILL.md`)

```markdown
---
name: selfhost-publish
description: Crear una página web con el contenido de una carpeta y publicarla en internet desde esta PC usando el comando `selfhost`. Usar cuando el usuario pida hacer, publicar, actualizar o ver el estado de una página o sitio web.
---

# Publicar un sitio con selfhost

## Antes de empezar
1. Ejecutá `selfhost doctor --json`. Si falta algo, corregilo con `selfhost doctor --fix` o explicale al usuario qué instalar.

## Crear el sitio
2. Leé la estructura de la carpeta del usuario y entendé qué contenido hay.
3. Generá el sitio dentro de `<carpeta>/site/`. **Nunca modifiques ni borres los archivos originales**; copiá los recursos que necesites a `site/`.
4. Preferí HTML/CSS/JS simples, sin paso de compilación, salvo que haga falta de verdad. Usá rutas relativas. Que se vea bien en celular.
5. No pongas claves, contraseñas ni datos privados en `site/`.
6. Si hace falta, creá `site/.selfhost.json`:
   - SPA: `{"version":1,"spa":true}`
   - WASM con threads: agregá los headers `Cross-Origin-Opener-Policy: same-origin` y `Cross-Origin-Embedder-Policy: require-corp`.

## Publicar
7. Ejecutá `selfhost publish ./site --name <nombre> --json` (sin `--yes`). Mostrale al usuario el resumen de lo que se va a exponer y **esperá su confirmación**.
8. Con el OK, repetí el comando con `--yes`.
9. Verificá con `curl -I <url>` que responde. Informá al usuario: la URL, el modo y las advertencias.

## Reglas
- Modo `quick`: la URL es **temporal** y Cloudflare lo ofrece para pruebas. Decíselo siempre y ofrecé configurar `named` para una URL permanente (ver docs del repo).
- Para actualizar un sitio: editá `site/` y volvé a ejecutar `selfhost publish` con el mismo `--name`.
- Para ver el estado: `selfhost status --json`. Para detener: `selfhost stop <nombre>`.
- Si el escáner de secretos bloquea la publicación, no uses banderas para saltearlo: mostrale los hallazgos al usuario.
```

---

## 11. Criterios de aceptación

- [ ] Con un agente real y la skill instalada, una carpeta con contenido (sin código) termina en un sitio online, con una sola confirmación del usuario.
- [ ] La URL pública abre desde otro dispositivo.
- [ ] Un juego WASM con threads funciona usando `.selfhost.json`.
- [ ] Mato el túnel: el supervisor lo reemplaza y `status` muestra la URL nueva.
- [ ] Mato el servidor: se reinicia solo.
- [ ] Suspendo y reanudo la PC: el sitio se recupera.
- [ ] Reinicio sesión o PC con `autostart on`: el sitio vuelve solo.
- [ ] `../`, `.env`, `.git` y archivos ocultos por la URL pública devuelven 404.
- [ ] Una clave de API en `site/` bloquea la publicación.
- [ ] Actualizar el sitio no corta la versión que está online.
- [ ] Sin telemetría. Sin procesos huérfanos tras `stop --all`.
- [ ] Binarios e instaladores generados para Windows, macOS y Linux; CI en verde.

---

## 12. Cuándo recién construir un cliente

No ahora. Solo si, tras **4 a 6 semanas de uso real**, hay evidencia de que mucha gente interesada **no usa agentes de código**. En ese caso: una app mínima (Tauri o Electron) que **solo llama a esta CLI** y no tiene lógica propia. No hace falta forkear Dyad ni bolt.diy. El plan para ese camino quedó archivado en `PLAN-APP-DYAD-archivado.md`.

---

## 13. Qué NO hacer

- No uses ni manejes tokens de suscripción de ningún proveedor de IA.
- No operes relays, hosting ni cuentas de usuario.
- No escuches en `0.0.0.0`.
- No agregues interfaz gráfica, MCP ni más túneles en la v1.
- No des por terminado un hito si sus tests no pasan.

---

## 14. Prompt de arranque (pegarlo en el agente dentro del repo vacío)

> Leé `PLAN.md` completo. Implementalo en Go, empezando por H0 y avanzando hito por hito hasta H5, sin pedirme confirmación entre hitos. Ante dudas menores decidí y registralo en `docs/DECISIONS.md`. Si algo te bloquea tras dos intentos, anotalo en `docs/BLOCKERS.md` y seguí. Verificá los flags de `cloudflared` y los comandos de autostart con la documentación oficial antes de usarlos. No uses tokens de suscripción, no agregues telemetría y no publiques nada sin mi aprobación. Al final de cada hito corré `go vet`, el formateo y los tests, y actualizá `docs/PROGRESS.md`.
