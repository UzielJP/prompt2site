# prompt2site

<p align="left">
  <b>Español</b> | <a href="README.md">Read in English</a>
</p>

> Dale un prompt a tu agente de IA (o ejecutá un comando) para convertir cualquier carpeta local en un sitio web público y seguro — alojado directamente desde tu PC.

`prompt2site` es una herramienta ligera (binario único en Go, sin dependencias externas) diseñada para agentes de IA y desarrolladores:
1. **Inspecciona y genera** un sitio web listo para publicar a partir de cualquier carpeta usando **5 templates embebidos** (`wasm-games`, `photo-wall`, `docs`, `landing`, `file-gallery`) o el HTML creado por tu agente.
2. Crea una **copia congelada y segura** (release) del directorio `site/` de tu proyecto y **escanea automáticamente en busca de secretos**, claves privadas o variables de entorno para evitar filtraciones accidentales.
3. Sirve el contenido únicamente en `127.0.0.1` con cabeceras de seguridad estrictas, soporte SPA, clean URLs y WebAssembly (`application/wasm`).
4. Lo expone a internet mediante túneles seguros (`quick`, `named` con dominio propio en Cloudflare, o `ssh` como respaldo).
5. Un demonio en segundo plano supervisa la conexión, reinicia el servidor o el túnel si fallan, rota URLs ante caídas y levanta los sitios tras reiniciar la PC.

---

## ⚡ Instalación en 3 pasos

### 1. Descargá e instalá `prompt2site`

**En Linux / macOS:**
```bash
curl -fsSL https://raw.githubusercontent.com/UzielJP/prompt2site/main/install.sh | sh
```

**En Windows (PowerShell):**
```powershell
irm https://raw.githubusercontent.com/UzielJP/prompt2site/main/install.ps1 | iex
```

*(O compilalo desde el código fuente con `go install ./cmd/prompt2site`)*

### 2. Registrá las skills para tus agentes de IA

```bash
prompt2site install-skill
```
*Detecta automáticamente agentes como Claude Code, Codex CLI, Cursor o Gemini CLI y les enseña a usar `prompt2site`.*

### 3. Verificá y corregí requisitos con `doctor`

```bash
prompt2site doctor --fix
```
*Verifica permisos, puertos, cliente SSH y descarga la versión oficial de `cloudflared` si no está presente en tu PATH.*

---

## 🚀 Uso rápido

### Con un agente de IA (Prompt → Site)
Simplemente pedile a tu agente:
> *"Armá una página para presentar los documentos de esta carpeta y publicala con prompt2site."*

El agente inspeccionará la carpeta, generará el contenido en `<carpeta>/site/`, te mostrará el resumen de archivos a exponer, esperará tu confirmación y te devolverá la URL pública.

### Desde la terminal

1. Colocá tu sitio estático en `./mi-sitio/site/index.html` (o generalo con `prompt2site scaffold ./mi-sitio`).
2. Hacé una previsualización de lo que se publicará (código 2):
   ```bash
   prompt2site publish ./mi-sitio --name demo
   ```
3. Publicalo con confirmación explícita (`--yes`):
   ```bash
   prompt2site publish ./mi-sitio --name demo --yes
   ```
4. Consultá el estado de tus sitios:
   ```bash
   prompt2site status
   ```

---

## 🎨 Generación de sitios con templates

No necesitás escribir HTML a mano ni usar IA para armar una página a partir de una carpeta con archivos:

```bash
# 1. Analizar una carpeta y ver qué template se recomienda
prompt2site inspect ./mi-carpeta

# 2. Generar automáticamente ./mi-carpeta/site/ con el template sugerido
prompt2site scaffold ./mi-carpeta

# 3. Previsualizar y publicar
prompt2site publish ./mi-carpeta --name mi-sitio
prompt2site publish ./mi-carpeta --name mi-sitio --yes
```

`prompt2site` incluye **5 templates embebidos** (`wasm-games`, `photo-wall`, `docs`, `landing`, `file-gallery`) que consumen un contrato unificado `site/content.json`. Consultá el detalle completo en [docs/TEMPLATES.md](docs/TEMPLATES.md).

---

## 🤖 Integración MCP (Model Context Protocol)

`prompt2site` expone sus operaciones como servidor MCP nativo sobre `stdio` (JSON-RPC 2.0) mediante `prompt2site mcp-serve`, ofreciendo las tools `inspect_directory`, `list_templates`, `scaffold_site`, `publish_site`, `site_status` y `stop_site`.

Ejemplo de configuración para Claude Desktop o Cursor:
```json
{
  "mcpServers": {
    "prompt2site": {
      "command": "prompt2site",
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

- **Tu PC es el servidor:** `prompt2site` corre en tu computadora local. El contenido estático se sirve directamente desde tu máquina hacia el túnel.
- **Sin servidores intermedios:** El proyecto `prompt2site` **no opera ningún servicio de hosting, servidor relay, base de datos en la nube ni recopila telemetría de ningún tipo.**
- **Sin telemetría:** Cero llamadas analíticas, cero rastreo, cero tokens de suscripciones de IA.
- **Aislamiento seguro:** El servidor local escucha **exclusivamente en `127.0.0.1`** (nunca en `0.0.0.0`).
- **Defensa contra filtraciones:** La release congelada excluye automáticamente `node_modules`, `.git`, `.env*`, `.prompt2site*`, archivos ocultos y symlinks.

---

## ⚠️ Aviso de uso aceptable y descargo de responsabilidad

### Aviso de uso aceptable
`prompt2site` fue diseñado para compartir prototipos, sitios estáticos personales, dashboards locales y proyectos generados con IA. No utilices esta herramienta para servir contenido malicioso, phishing, distribución de malware, spam ni ningún material que infrinja los términos de servicio de los proveedores de túneles (Cloudflare y localhost.run) ni las leyes aplicables de tu jurisdicción.

### Descargo de garantía (Disclaimer)
Este software se distribuye bajo la licencia **Apache License, Version 2.0 (Apache-2.0)** "tal cual", sin garantías de ningún tipo, expresas o implícitas. Los autores no se hacen responsables de ninguna interrupción del servicio, pérdida de datos, exposición accidental por mala configuración del usuario ni del uso indebido que terceros hagan de esta herramienta.

---

## 📖 Comandos disponibles

| Comando | Descripción |
|---|---|
| `prompt2site inspect <carpeta> [--json]` | Inspecciona una carpeta, clasifica archivos y sugiere el template ideal. |
| `prompt2site scaffold <carpeta> [--template T] [--force]` | Genera `<carpeta>/site/` completo usando un template embebido y valida rutas. |
| `prompt2site publish <carpeta>` | Crea release, escanea secretos y expone el sitio (requiere `--yes`). |
| `prompt2site status [--json]` | Muestra el estado, URLs activas y salud de todos los sitios. |
| `prompt2site logs <sitio>` | Muestra los últimos eventos de conexión, salud y supervisor. |
| `prompt2site stop <sitio> \| --all` | Detiene y despublica un sitio o todos los sitios. |
| `prompt2site autostart on\|off` | Configura el demonio para iniciar automáticamente con tu sesión de usuario. |
| `prompt2site doctor [--fix]` | Diagnostica dependencias del sistema y repara lo necesario. |
| `prompt2site install-skill [--project <dir>]` | Instala las skills en agentes de IA y crea `AGENTS.md` opcional. |
| `prompt2site mcp-serve` | Inicia el servidor MCP sobre stdio (JSON-RPC 2.0) para agentes de IA. |
| `prompt2site daemon` | Proceso en segundo plano para supervisión y ciclo de vida. |

---

## 📄 Licencia

Apache-2.0. Consultá [LICENSE](LICENSE) y [NOTICE](NOTICE).
English documentation available at [README.md](README.md).
