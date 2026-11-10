# prompt2site

<p align="left">
  <b>English</b> | <a href="README.es.md">Leer en Español</a>
</p>

> Give your AI agent a prompt (or run a single command) to turn any local folder into a live, secure public website — hosted directly from your PC.

`prompt2site` is a lightweight, single-binary Go tool (zero external dependencies) built for AI coding agents and developers:
1. **Inspects & scaffolds** any folder into a ready-to-publish website using **5 built-in templates** (`wasm-games`, `photo-wall`, `docs`, `landing`, `file-gallery`) or your agent's custom HTML.
2. Creates a **secure, frozen release** of your project's `site/` directory and **automatically scans for secrets**, private keys, or `.env` variables to prevent accidental leaks.
3. Serves static files strictly on `127.0.0.1` with hardened security headers, SPA mode, clean URLs, and WebAssembly (`application/wasm`) support.
4. Exposes the website to the internet through secure tunnels (`quick`, `named` with custom domain on Cloudflare, or `ssh` fallback).
5. A background daemon supervises connection health, automatically restarts crashed servers or tunnels, rotates URLs if dropped, and restores sites on system reboot.

---

## ⚡ 3-Step Installation

### 1. Download and install `prompt2site`

**Linux / macOS:**
```bash
curl -fsSL https://raw.githubusercontent.com/UzielJP/prompt2site/main/install.sh | sh
```

**Windows (PowerShell):**
```powershell
irm https://raw.githubusercontent.com/UzielJP/prompt2site/main/install.ps1 | iex
```

*(Or compile directly from source: `go install ./cmd/prompt2site`)*

### 2. Register the skills for your AI agents

```bash
prompt2site install-skill
```
*Automatically detects coding agents such as Claude Code, Codex CLI, Cursor, or Gemini CLI and teaches them how to inspect, scaffold, and publish sites with `prompt2site`.*

### 3. Check and fix requirements with `doctor`

```bash
prompt2site doctor --fix
```
*Verifies permissions, local ports, SSH client, and downloads the official verified `cloudflared` binary if not present in your PATH.*

---

## 🚀 Quick Start

### Using an AI Agent (Prompt → Site)
Simply ask your agent:
> *"Build a landing page showcasing the files in this folder and publish it with prompt2site."*

The agent will inspect the directory, scaffold or generate the site inside `<folder>/site/`, show you a preview of files to be exposed, await your explicit confirmation, and return the public URL.

### From the Terminal

1. Place your static site inside `./my-site/site/index.html` (or generate it with `prompt2site scaffold ./my-site`).
2. Preview what will be exposed (exits with code 2 without `--yes`):
   ```bash
   prompt2site publish ./my-site --name demo
   ```
3. Publish with confirmation:
   ```bash
   prompt2site publish ./my-site --name demo --yes
   ```
4. Check your running sites:
   ```bash
   prompt2site status
   ```

---

## 🎨 Site Generation with Built-in Templates

You can generate a complete website from any folder of files without writing HTML or needing an AI agent:

```bash
# 1. Inspect a folder and see the recommended template
prompt2site inspect ./my-folder

# 2. Generate ./my-folder/site/ using the suggested template
prompt2site scaffold ./my-folder

# 3. Preview and publish
prompt2site publish ./my-folder --name my-site
prompt2site publish ./my-folder --name my-site --yes
```

`prompt2site` ships with **5 embedded templates** (`wasm-games`, `photo-wall`, `docs`, `landing`, `file-gallery`) powered by a unified `site/content.json` contract. See [docs/TEMPLATES.md](docs/TEMPLATES.md) for details.

---

## 🤖 MCP Integration (Model Context Protocol)

`prompt2site` includes a built-in stdio MCP server (`prompt2site mcp-serve`) speaking JSON-RPC 2.0, exposing `inspect_directory`, `list_templates`, `scaffold_site`, `publish_site`, `site_status`, and `stop_site`.

Example configuration for Claude Desktop or Cursor:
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
See [docs/MCP.md](docs/MCP.md) for full documentation.

---

## 🌐 Tunnel Modes

- **`quick` (default):** Uses free Cloudflare Quick Tunnels (`*.trycloudflare.com`). **The URL is temporary and intended exclusively for testing, quick sharing, and development.** No registration or Cloudflare account required.
- **`named` (production / permanent):** For a stable URL using your own custom domain in Cloudflare. Requires a free Cloudflare Zero Trust account. Follow our step-by-step guide in [docs/NAMED-TUNNEL.md](docs/NAMED-TUNNEL.md).
- **`ssh` (fallback):** Connects via `localhost.run` using your system's native SSH client. Automatically triggered as a fallback if `cloudflared` fails repeatedly.

---

## 🔒 Privacy & Architecture: What it is and what it is NOT

- **Your PC is the server:** `prompt2site` runs on your local machine. Static files are served directly from your storage to the tunnel.
- **No intermediary servers:** The `prompt2site` project **does NOT operate any hosting service, relay servers, cloud databases, or collect any analytics/telemetry.**
- **No telemetry:** Zero tracking, zero phone-home metrics, zero AI subscription tokens.
- **Loopback isolation:** The local web server listens **strictly on `127.0.0.1`** (never on `0.0.0.0`).
- **Leak prevention:** Releases strictly exclude `node_modules`, `.git`, `.env*`, `.prompt2site*`, dotfiles, and symlinks.

---

## ⚠️ Acceptable Use Notice & Warranty Disclaimer

### Acceptable Use Notice
`prompt2site` is designed for sharing prototypes, personal static websites, local dashboards, and AI-generated projects. Do not use this tool to serve malicious content, phishing pages, malware distribution, spam, or any material violating tunnel provider terms of service (Cloudflare or localhost.run) or applicable local laws.

### Warranty Disclaimer
This software is provided under the **Apache License, Version 2.0 (Apache-2.0)** "as is", without warranty of any kind, express or implied. The authors are not liable for any service interruptions, data loss, accidental exposure resulting from user misconfiguration, or misuse of this tool by third parties.

---

## 📖 Command Reference

| Command | Description |
|---|---|
| `prompt2site inspect <folder> [--json]` | Inspects a folder, classifies files, and suggests the best template. |
| `prompt2site scaffold <folder> [--template T] [--force]` | Generates `<folder>/site/` using an embedded template and validates paths. |
| `prompt2site publish <folder>` | Creates release, scans for secrets, and serves/exposes the site (requires `--yes`). |
| `prompt2site status [--json]` | Displays status, active URLs, and health metrics for all sites. |
| `prompt2site logs <site>` | Shows recent health, supervisor, and connection events. |
| `prompt2site stop <site> \| --all` | Stops and unpublishes one or all sites. |
| `prompt2site autostart on\|off` | Configures the daemon to launch on user login. |
| `prompt2site doctor [--fix]` | Diagnoses system dependencies and fixes issues. |
| `prompt2site install-skill [--project <dir>]` | Installs the skills into detected AI agents and optionally creates `AGENTS.md`. |
| `prompt2site mcp-serve` | Starts the stdio MCP server (JSON-RPC 2.0) for AI agents. |
| `prompt2site daemon` | Background process managing supervision and site lifecycle. |

---

## 📄 License

Apache-2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
Documentación en español disponible en [README.es.md](README.es.md).
