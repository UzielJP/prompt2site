# selfhost

<p align="left">
  <b>English</b> | <a href="README.es.md">Leer en Español</a>
</p>

> Publish any folder from your computer as a live, secure website with a single command or directly through your AI coding agents.

`selfhost` is a lightweight, single-binary Go tool (zero external dependencies) that:
1. Creates a **secure, frozen copy** (release) of your project's `site/` folder.
2. Automatically scans for secrets, private keys, or `.env` variables to prevent accidental data leaks.
3. Serves static files strictly on `127.0.0.1` with hardened security headers, SPA mode, clean URLs, and WebAssembly (`application/wasm`) support.
4. Exposes the website to the internet through secure tunnels (`quick`, `named` with custom domain on Cloudflare, or `ssh` fallback).
5. A background daemon supervises connection health, automatically restarts crashed servers or tunnels, rotates URLs if dropped, and restores sites on system reboot.

---

## ⚡ 3-Step Installation

### 1. Download and install `selfhost`

**Linux / macOS:**
```bash
curl -fsSL https://raw.githubusercontent.com/UzielJP/prompt2site/main/install.sh | sh
```

**Windows (PowerShell):**
```powershell
irm https://raw.githubusercontent.com/UzielJP/prompt2site/main/install.ps1 | iex
```

*(Or compile directly from source: `go install ./cmd/selfhost`)*

### 2. Register the skill for your AI agents

```bash
selfhost install-skill
```
*Automatically detects coding agents such as Claude Code, Codex CLI, Cursor, or Gemini CLI and teaches them how to use `selfhost`.*

### 3. Check and fix requirements with `doctor`

```bash
selfhost doctor --fix
```
*Verifies permissions, local ports, SSH client, and downloads the official verified `cloudflared` binary if not present in your PATH.*

---

## 🚀 Quick Start

### Using an AI Agent
Simply ask your agent:
> *"Build a landing page showcasing the files in this folder and publish it with selfhost."*

The agent will place files in `<folder>/site/`, show you a preview of files to be exposed, await your explicit confirmation, and return the public URL.

### From the Terminal

1. Place your static site inside `./my-site/site/index.html`.
2. Preview what will be exposed (exits with code 2 without `--yes`):
   ```bash
   selfhost publish ./my-site --name demo
   ```
3. Publish with confirmation:
   ```bash
   selfhost publish ./my-site --name demo --yes
   ```
4. Check your running sites:
   ```bash
   selfhost status
   ```

---

## 🎨 Site Generation with Built-in Templates

You can generate a complete website from any folder of files without writing HTML or needing an AI agent:

```bash
# 1. Inspect a folder and see the recommended template
selfhost inspect ./my-folder

# 2. Generate ./my-folder/site/ using the suggested template
selfhost scaffold ./my-folder

# 3. Preview and publish
selfhost publish ./my-folder --name my-site
selfhost publish ./my-folder --name my-site --yes
```

`selfhost` ships with **5 embedded templates** (`wasm-games`, `photo-wall`, `docs`, `landing`, `file-gallery`) powered by a unified `site/content.json` contract. See [docs/TEMPLATES.md](docs/TEMPLATES.md) for details.

---

## 🤖 MCP Integration (Model Context Protocol)

`selfhost` includes a built-in stdio MCP server (`selfhost mcp-serve`) speaking JSON-RPC 2.0, exposing `inspect_directory`, `list_templates`, `scaffold_site`, `publish_site`, `site_status`, and `stop_site`.

Example configuration for Claude Desktop or Cursor:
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
See [docs/MCP.md](docs/MCP.md) for full documentation.

---

## 🌐 Tunnel Modes

- **`quick` (default):** Uses free Cloudflare Quick Tunnels (`*.trycloudflare.com`). **The URL is temporary and intended exclusively for testing, quick sharing, and development.** No registration or Cloudflare account required.
- **`named` (production / permanent):** For a stable URL using your own custom domain in Cloudflare. Requires a free Cloudflare Zero Trust account. Follow our step-by-step guide in [docs/NAMED-TUNNEL.md](docs/NAMED-TUNNEL.md).
- **`ssh` (fallback):** Connects via `localhost.run` using your system's native SSH client. Automatically triggered as a fallback if `cloudflared` fails repeatedly.

---

## 🔒 Privacy & Architecture: What it is and what it is NOT

- **Your PC is the server:** `selfhost` runs on your local machine. Static files are served directly from your storage to the tunnel.
- **No intermediary servers:** The `selfhost` project **does NOT operate any hosting service, relay servers, cloud databases, or collect any analytics/telemetry.**
- **No telemetry:** Zero tracking, zero phone-home metrics, zero AI subscription tokens.
- **Loopback isolation:** The local web server listens **strictly on `127.0.0.1`** (never on `0.0.0.0`).
- **Leak prevention:** Releases strictly exclude `node_modules`, `.git`, `.env*`, `.selfhost*`, dotfiles, and symlinks.

---

## ⚠️ Acceptable Use Notice & Warranty Disclaimer

### Acceptable Use Notice
`selfhost` is designed for sharing prototypes, personal static websites, local dashboards, and AI-generated projects. Do not use this tool to serve malicious content, phishing pages, malware distribution, spam, or any material violating tunnel provider terms of service (Cloudflare or localhost.run) or applicable local laws.

### Warranty Disclaimer
This software is provided under the **GNU Affero General Public License v3.0 (AGPL-3.0)** "as is", without warranty of any kind, express or implied. The authors are not liable for any service interruptions, data loss, accidental exposure resulting from user misconfiguration, or misuse of this tool by third parties.

---

## 📖 Command Reference

| Command | Description |
|---|---|
| `selfhost inspect <folder> [--json]` | Inspects a folder, classifies files, and suggests the best template. |
| `selfhost scaffold <folder> [--template T] [--force]` | Generates `<folder>/site/` using an embedded template and validates paths. |
| `selfhost publish <folder>` | Creates release, scans for secrets, and serves/exposes the site (requires `--yes`). |
| `selfhost status [--json]` | Displays status, active URLs, and health metrics for all sites. |
| `selfhost logs <site>` | Shows recent health, supervisor, and connection events. |
| `selfhost stop <site> \| --all` | Stops and unpublishes one or all sites. |
| `selfhost autostart on\|off` | Configures the daemon to launch on user login. |
| `selfhost doctor [--fix]` | Diagnoses system dependencies and fixes issues. |
| `selfhost install-skill [--project <dir>]` | Installs the skills into detected AI agents and optionally creates `AGENTS.md`. |
| `selfhost mcp-serve` | Starts the stdio MCP server (JSON-RPC 2.0) for AI agents. |
| `selfhost daemon` | Background process managing supervision and site lifecycle. |

---

## 📄 License

AGPL-3.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
Documentación en español disponible en [README.es.md](README.es.md).
