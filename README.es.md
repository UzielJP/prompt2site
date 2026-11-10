# selfhost

<p align="left">
  <b>Español</b> | <a href="README.md">Read in English</a>
</p>

> Publicá cualquier carpeta de tu PC como sitio web con un solo comando o directamente a través de tus agentes de IA.

`selfhost` es una herramienta ligera (binario único en Go, sin dependencias externas) que:
1. Crea una **copia congelada y segura** (release) del directorio `site/` de tu proyecto.
2. Escanea automáticamente en busca de secretos, claves privadas o variables de entorno para evitar filtraciones accidentales.
3. Sirve el contenido únicamente en `127.0.0.1` con cabeceras de seguridad estrictas, soporte SPA, clean URLs y WebAssembly (`application/wasm`).
4. Lo expone a internet mediante túneles seguros (`quick`, `named` con dominio propio en Cloudflare, o `ssh` como respaldo).
5. Un demonio en segundo plano supervisa la conexión, reinicia el servidor o el túnel si fallan, rota URLs ante caídas y levanta los sitios tras reiniciar la PC.

---

## ⚡ Instalación en 3 pasos

### 1. Descargá e instalá `selfhost`

**En Linux / macOS:**
```bash
curl -fsSL https://raw.githubusercontent.com/UzielJP/prompt2site/main/install.sh | sh
```

**En Windows (PowerShell):**
```powershell
irm https://raw.githubusercontent.com/UzielJP/prompt2site/main/install.ps1 | iex
```

*(O compilalo desde el código fuente con `go install ./cmd/selfhost`)*

### 2. Registrá la skill para tus agentes de IA

```bash
selfhost install-skill
```
*Detecta automáticamente agentes como Claude Code, Codex CLI, Cursor o Gemini CLI y les enseña a usar `selfhost`.*

### 3. Verificá y corregí requisitos con `doctor`

```bash
selfhost doctor --fix
```
*Verifica permisos, puertos, cliente SSH y descarga la versión oficial de `cloudflared` si no está presente en tu PATH.*

---

## 🚀 Uso rápido

### Con un agente de IA
Simplemente pedile a tu agente:
> *"Armá una página para presentar los documentos de esta carpeta y publicala con selfhost."*

El agente creará el contenido en `<carpeta>/site/`, te mostrará el resumen de archivos a exponer, esperará tu confirmación y te devolverá la URL pública.

### Desde la terminal

1. Colocá tu sitio estático en `./mi-sitio/site/index.html`.
2. Hacé una previsualización de lo que se publicará (código 2):
   ```bash
   selfhost publish ./mi-sitio --name demo
   ```
3. Publicalo con confirmación explícita (`--yes`):
   ```bash
   selfhost publish ./mi-sitio --name demo --yes
   ```
4. Consultá el estado de tus sitios:
   ```bash
   selfhost status
   ```

---

## 🎨 Generación de sitios con templates

No necesitás escribir HTML a mano ni usar IA para armar una página a partir de una carpeta con archivos:

```bash
# 1. Analizar una carpeta y ver qué template se recomienda
selfhost inspect ./mi-carpeta

# 2. Generar automáticamente ./mi-carpeta/site/ con el template sugerido
selfhost scaffold ./mi-carpeta

# 3. Previsualizar y publicar
selfhost publish ./mi-carpeta --name mi-sitio
selfhost publish ./mi-carpeta --name mi-sitio --yes
```

`selfhost` incluye **5 templates embebidos** (`wasm-games`, `photo-wall`, `docs`, `landing`, `file-gallery`) que consumen un contrato unificado `site/content.json`. Consultá el detalle completo en [docs/TEMPLATES.md](docs/TEMPLATES.md).

---

## 🤖 Integración MCP (Model Context Protocol)

`selfhost` expone sus operaciones como servidor MCP nativo sobre `stdio` (JSON-RPC 2.0) mediante `selfhost mcp-serve`, ofreciendo las tools `inspect_directory`, `list_templates`, `scaffold_site`, `publish_site`, `site_status` y `stop_site`.

Ejemplo de configuración para Claude Desktop o Cursor:
```json
{
  "mcpServers": {
    "selfhost": {
      "command": "selfhost",
      "args": ["mcp-serve"]
    }
  }
}
```
Consultá la guía completa en [docs/MCP.md](docs/MCP.md).

---

## 🌐 Modos de túnel

- **`quick` (por defecto):** Utiliza los Quick Tunnels gratuitos de Cloudflare (`*.trycloudflare.com`). **La URL es temporal y está pensada únicamente para pruebas, demostraciones y desarrollo.** No requiere registro ni cuenta.
- **`named` (producción / permanente):** Para una URL permanente con tu propio dominio en Cloudflare. Requiere cuenta gratuita de Cloudflare Zero Trust. Seguí la guía paso a paso en [docs/NAMED-TUNNEL.md](docs/NAMED-TUNNEL.md).
- **`ssh` (respaldo):** Conexión vía `localhost.run` mediante el cliente SSH nativo del sistema operativo. Se activa de forma automática si `cloudflared` falla repetidamente.

---

## 🔒 Privacidad y arquitectura: Qué es y qué NO es

- **Tu PC es el servidor:** `selfhost` corre en tu computadora local. El contenido estático se sirve directamente desde tu máquina hacia el túnel.
- **Sin servidores intermedios:** El proyecto `selfhost` **no opera ningún servicio de hosting, servidor relay, base de datos en la nube ni recopila telemetría de ningún tipo.**
- **Sin telemetría:** Cero llamadas analíticas, cero rastreo, cero tokens de suscripciones de IA.
- **Aislamiento seguro:** El servidor local escucha **exclusivamente en `127.0.0.1`** (nunca en `0.0.0.0`).
- **Defensa contra filtraciones:** La release congelada excluye automáticamente `node_modules`, `.git`, `.env*`, `.selfhost*`, archivos ocultos y symlinks.

---

## ⚠️ Aviso de uso aceptable y descargo de responsabilidad

### Aviso de uso aceptable
`selfhost` fue diseñado para compartir prototipos, sitios estáticos personales, dashboards locales y proyectos generados con IA. No utilices esta herramienta para servir contenido malicioso, phishing, distribución de malware, spam ni ningún material que infrinja los términos de servicio de los proveedores de túneles (Cloudflare y localhost.run) ni las leyes aplicables de tu jurisdicción.

### Descargo de garantía (Disclaimer)
Este software se distribuye bajo la licencia **GNU Affero General Public License v3.0 (AGPL-3.0)** "tal cual", sin garantías de ningún tipo, expresas o implícitas. Los autores no se hacen responsables de ninguna interrupción del servicio, pérdida de datos, exposición accidental por mala configuración del usuario ni del uso indebido que terceros hagan de esta herramienta.

---

## 📖 Comandos disponibles

| Comando | Descripción |
|---|---|
| `selfhost inspect <carpeta> [--json]` | Inspecciona una carpeta, clasifica archivos y sugiere el template ideal. |
| `selfhost scaffold <carpeta> [--template T] [--force]` | Genera `<carpeta>/site/` completo usando un template embebido y valida rutas. |
| `selfhost publish <carpeta>` | Crea release, escanea secretos y expone el sitio (requiere `--yes`). |
| `selfhost status [--json]` | Muestra el estado, URLs activas y salud de todos los sitios. |
| `selfhost logs <sitio>` | Muestra los últimos eventos de conexión, salud y supervisor. |
| `selfhost stop <sitio> \| --all` | Detiene y despublica un sitio o todos los sitios. |
| `selfhost autostart on\|off` | Configura el demonio para iniciar automáticamente con tu sesión de usuario. |
| `selfhost doctor [--fix]` | Diagnostica dependencias del sistema y repara lo necesario. |
| `selfhost install-skill [--project <dir>]` | Instala las skills en agentes de IA y crea `AGENTS.md` opcional. |
| `selfhost mcp-serve` | Inicia el servidor MCP sobre stdio (JSON-RPC 2.0) para agentes de IA. |
| `selfhost daemon` | Proceso en segundo plano para supervisión y ciclo de vida. |

---

## 📄 Licencia

AGPL-3.0. Consultá [LICENSE](LICENSE) y [NOTICE](NOTICE).
English documentation available at [README.md](README.md).

