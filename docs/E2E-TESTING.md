# Guía de Pruebas End-to-End (E2E) con Agentes Reales

Esta guía detalla el procedimiento paso a paso para probar `prompt2site` en un entorno real con dos agentes de IA de código: **Claude Code** y **Codex CLI** (o Cursor / Gemini CLI), abarcando dos escenarios representativos:
1. **Escenario 1:** Carpeta con contenido mixto (imágenes, documentos, notas).
2. **Escenario 2:** Juego o aplicación WebAssembly (WASM) multihilo que requiere aislamiento de origen cruzado (`SharedArrayBuffer`).

---

## Preparación del entorno de pruebas

Antes de comenzar, compilá el binario e instalá la skill globalmente:

```bash
# 1. Compilar el binario
go build -o prompt2site.exe ./cmd/prompt2site

# 2. Diagnosticar el entorno y descargar cloudflared si falta
./prompt2site.exe doctor --fix

# 3. Instalar la skill en todos los agentes detectados en tu máquina
./prompt2site.exe install-skill
```

Verificá que la salida de `install-skill` muestre que se copió a las carpetas de tus agentes (por ejemplo `~/.claude/skills/prompt2site-publish` o `~/.codex/skills/prompt2site-publish`).

---

## Prueba 1: Contenido mixto con Claude Code

### 1. Preparar la carpeta de prueba
Creá una carpeta con archivos variados fuera del repositorio:

```bash
mkdir C:\temp\prueba-mixta
cd C:\temp\prueba-mixta

# Crear archivos de ejemplo
echo "# Mi Diario de Viaje" > notas.md
echo "Documento de prueba" > documento.txt
# (Podés copiar una o dos fotos .jpg o .png a esta carpeta)
```

### 2. Ejecutar Claude Code
Iniciá Claude Code dentro de esa carpeta:

```bash
claude
```

Y dale la siguiente instrucción:

> *"Revisá los archivos que hay en esta carpeta. Armá una página web atractiva y moderna en `site/` que presente estos documentos con estilo limpio y responsivo. Luego publicala a internet usando la skill prompt2site-publish."*

### 3. Qué debe ocurrir:
1. Claude Code inspeccionará los archivos de la carpeta sin tocar los originales.
2. Generará `site/index.html` y `site/style.css`.
3. Ejecutará `prompt2site publish . --name diario-viaje --json` (sin `--yes`).
4. La CLI devolverá **código de salida 2** con el resumen de archivos, tamaño y modo `quick`.
5. Claude Code se detendrá y te pedirá **confirmación explícita** con el resumen en pantalla.
6. Al responderle *"Aprobado, publicalo"*, Claude Code ejecutará:
   `prompt2site publish . --name diario-viaje --yes --json`
7. Obtendrá la URL temporal `https://xxxx.trycloudflare.com`.
8. Ejecutará `curl -I <url>` para verificar que responde HTTP 200 y te presentará la URL activa.

### 4. Verificación manual:
- Abrí la URL desde tu celular (conectado por 4G/datos móviles, fuera de tu WiFi).
- Ejecutá `prompt2site status` en tu terminal para ver el sitio activo y la métrica de salud.

---

## Prueba 2: Juego WASM con hilos usando Codex CLI

Los juegos WASM modernos (Godot 4, Unity WebGL con multithreading, Raylib) requieren `SharedArrayBuffer`, lo que exige por estándar web dos cabeceras HTTP específicas:
- `Cross-Origin-Opener-Policy: same-origin`
- `Cross-Origin-Embedder-Policy: require-corp`

### 1. Preparar la carpeta del proyecto
```bash
mkdir C:\temp\prueba-wasm
cd C:\temp\prueba-wasm
```

### 2. Configurar la skill localmente en el proyecto
```bash
<ruta-repo>\prompt2site.exe install-skill --project .
```
Esto creará `AGENTS.md` y copiará la skill en `.agents/skills/prompt2site-publish/SKILL.md`.

### 3. Ejecutar Codex CLI
Iniciá Codex CLI:

```bash
codex
```

Y dale la siguiente instrucción:

> *"Crea una demo interactiva en `site/` que utilice WebAssembly y compruebe si `window.crossOriginIsolated` y `SharedArrayBuffer` están activos. Agregá la configuración necesaria en `site/.prompt2site.json` para que los encabezados COOP y COEP se envíen correctamente. Finalmente, publicalo con prompt2site."*

### 4. Qué debe ocurrir:
1. El agente creará `site/index.html` con un script que evalúe:
   ```javascript
   if (window.crossOriginIsolated) {
     console.log("Aislamiento de origen cruzado ACTIVO. Threads y SharedArrayBuffer disponibles.");
   }
   ```
2. Creará `site/.prompt2site.json`:
   ```json
   {
     "version": 1,
     "headers": {
       "Cross-Origin-Opener-Policy": "same-origin",
       "Cross-Origin-Embedder-Policy": "require-corp"
     }
   }
   ```
3. Ejecutará `prompt2site publish . --name demo-wasm` (recibiendo código 2).
4. Solicitará tu confirmación.
5. Con tu aprobación, publicará con `--yes`.

### 5. Verificación manual de cabeceras:
Probá las cabeceras directamente con `curl`:

```bash
curl -I https://<tu-url-generada>.trycloudflare.com/
```

Deberás ver en la respuesta:
```http
Cross-Origin-Opener-Policy: same-origin
Cross-Origin-Embedder-Policy: require-corp
X-Content-Type-Options: nosniff
Referrer-Policy: no-referrer
```

---

## Prueba 3: Resiliencia del Supervisor (Caídas y Recuperación)

Para comprobar la robustez del demonio sin depender de agentes:

1. Con un sitio corriendo (ej: `demo-wasm`), abrí el Administrador de Tareas o ejecutá en PowerShell:
   ```powershell
   Get-Process cloudflared | Stop-Process -Force
   ```
2. Observá los logs con:
   ```bash
   prompt2site logs demo-wasm
   ```
3. El supervisor detectará la caída, activará el backoff exponencial con jitter, relanzará `cloudflared` y actualizará la URL.
4. `prompt2site status` mostrará la nueva URL y el conteo de recuperaciones.

---

## Limpieza final

Para detener y despublicar todos los sitios creados durante la prueba:

```bash
prompt2site stop --all
```
Verificá con `prompt2site status` que no queda ningún sitio activo ni procesos huérfanos.

