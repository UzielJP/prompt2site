---
name: selfhost-publish
description: Crear una página web con el contenido de una carpeta y publicarla en internet desde esta PC usando el comando `selfhost`. Usar cuando el usuario pida hacer, publicar, actualizar o ver el estado de una página o sitio web.
---

# Publicar un sitio con selfhost

Esta skill te permite tomar los archivos de una carpeta, armar un sitio web y exponerlo a internet directamente desde la computadora del usuario usando `selfhost`.

---

## 1. Verificación inicial de requisitos

Antes de hacer nada, verificá que el entorno cuente con lo necesario:

```bash
selfhost doctor --json
```

- Si falta `cloudflared`, ejecutá `selfhost doctor --fix` para descargarlo automáticamente desde la release oficial de Cloudflare.
- Si falta `ssh`, avisale al usuario (el modo `quick` funciona igualmente sin `ssh`, pero `ssh` sirve de respaldo).
- Si algún puerto o permiso está bloqueado, revisá el detalle del JSON devuelto.

---

## 2. Inspeccionar la carpeta y crear el sitio con templates

> **REGLA IMPERATIVA:** Si hay un template disponible que cubra el caso (`wasm-games`, `photo-wall`, `docs`, `landing`, `file-gallery`), **usá el template con `selfhost scaffold`**. **NO inventes HTML libre** salvo que el usuario pida explícitamente algo que ningún template cubre.

1. **Inspeccioná la carpeta con `selfhost inspect`:**
   ```bash
   selfhost inspect <carpeta> --json
   ```
   Mostrale al usuario: *"Detecté N archivos, sugiero el template X. ¿Procedo?"*
2. **Generá `site/` con `selfhost scaffold`:**
   ```bash
   selfhost scaffold <carpeta> [--template X] [--force] --json
   ```
   > **REGLA CRÍTICA:** Nunca modifiques, renombres ni borres los archivos originales del usuario fuera de `site/`.
3. **Personalizá `site/content.json` si el usuario lo pidió:**
   Ajustá `title`, `description`, `theme` (`"dark"`, `"light"`, `"auto"`) o las descripciones de `items` en `site/content.json` sin inventar HTML nuevo.
4. **Seguridad y privacidad:**
   - **NUNCA** coloques claves de API, contraseñas, tokens ni archivos `.env` dentro de `site/`.
   - `selfhost` cuenta con un escáner estricto de secretos: si encuentra un patrón de clave privada o token, **bloqueará** la publicación.
5. **Configuración opcional (`site/.selfhost.json`):**
   `selfhost scaffold` ya genera `site/.selfhost.json` automáticamente (incluyendo cabeceras COOP/COEP para `wasm-games`). Si necesitás ajustarlo manualmente:
   - Para Single Page Applications (SPA):
     ```json
     {
       "version": 1,
       "spa": true
     }
     ```
   - Para URLs limpias (ej. `/acerca` sirve `/acerca.html`):
     ```json
     {
       "version": 1,
       "cleanUrls": true
     }
     ```
   - Para juegos o módulos WebAssembly (WASM) multihilo (requieren SharedArrayBuffer):
     ```json
     {
       "version": 1,
       "headers": {
         "Cross-Origin-Opener-Policy": "same-origin",
         "Cross-Origin-Embedder-Policy": "require-corp"
       }
     }
     ```

---

## 3. Publicar el sitio

### Paso 3.1: Previsualización y confirmación (código de salida 2)
Ejecutá `publish` sin `--yes`:

```bash
selfhost publish <carpeta> --name <nombre-del-sitio> --json
```

- Este paso escanea secretos, genera la release congelada y calcula el resumen de archivos y bytes que se expondrán.
- **Sin `--yes`, el comando saldrá siempre con código de salida 2.**
- Mostrale al usuario el resumen exacto (cantidad de archivos, tamaño total, modo de túnel) y **pedí su confirmación explícita** antes de continuar.

### Paso 3.2: Exposición efectiva a internet (con `--yes`)
Una vez que el usuario dé su aprobación:

```bash
selfhost publish <carpeta> --name <nombre-del-sitio> --yes --json
```

- `selfhost` iniciará el servidor local en `127.0.0.1` y activará el túnel.
- Obtené la `publicUrl` de la respuesta JSON.
- Verificá de inmediato la disponibilidad con una solicitud HEAD:
  ```bash
  curl -I <publicUrl>
  ```
- Entregale al usuario la URL pública, el modo utilizado y las recomendaciones correspondientes.

---

## 4. Reglas sobre los modos de túnel

1. **Modo `quick` (por defecto):**
   - Utiliza Quick Tunnels de Cloudflare (`*.trycloudflare.com`).
   - **La URL es temporal y pensada exclusivamente para pruebas o demostraciones.**
   - Aclará siempre esto al usuario.
2. **Modo `named` (producción / permanente):**
   - Requiere un dominio propio en Cloudflare y configurar el túnel previamente (ver `docs/NAMED-TUNNEL.md`).
   - Comando:
     ```bash
     selfhost publish <carpeta> --name <nombre> --mode named --port <puerto> --public-url https://tudominio.com --tunnel-token "<token>" --yes
     ```
3. **Modo `ssh` (respaldo):**
   - Utiliza `localhost.run` mediante el cliente SSH del sistema. Es automático como respaldo si `cloudflared` falla.

---

## 5. Operaciones posteriores

- **Ver sitios activos y salud:**
  ```bash
  selfhost status --json
  ```
- **Ver registros y eventos de recuperación:**
  ```bash
  selfhost logs <nombre-del-sitio> --json
  ```
- **Actualizar el contenido:**
  Modificá los archivos en `site/` y ejecutá nuevamente `selfhost publish <carpeta> --name <nombre-del-sitio> --yes`. El reemplazo de la release es atómico y sin corte de servicio.
- **Detener un sitio:**
  ```bash
  selfhost stop <nombre-del-sitio>
  ```
- **Detener todo el demonio:**
  ```bash
  selfhost stop --all
  ```

