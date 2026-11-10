---
name: prompt2site-make-page
description: Inspeccionar una carpeta, generar un sitio web usando templates predefinidos (`prompt2site scaffold`) y publicarlo en internet desde esta PC usando `prompt2site`. Usar cuando el usuario pida armar, generar o publicar una página web con los archivos de una carpeta.
---

# Crear y publicar una página con prompt2site (`prompt2site-make-page`)

Esta skill te permite inspeccionar cualquier carpeta del usuario, generar un sitio web profesional a partir de los templates integrados en `prompt2site` y publicarlo a internet desde su propia PC.

> **REGLA IMPERATIVA:** Si hay un template disponible que cubra el caso (`file-gallery`, `photo-wall`, `landing`, `docs`, `wasm-games`), **USÁ EL TEMPLATE mediante `prompt2site scaffold`**. **NO inventes HTML libre** salvo que el usuario pida explícitamente un diseño a medida que ningún template cubra.

---

## Flujo estricto paso a paso

Seguí siempre este orden exacto:

### Paso 1: Verificar requisitos del entorno
```bash
prompt2site doctor --json
```
- Si falta `cloudflared`, ejecutá `prompt2site doctor --fix` para descargarlo automáticamente con verificación SHA256.
- Si el usuario tiene el servidor MCP configurado (`prompt2site mcp-serve`), también podés usar las tools MCP equivalentes (`inspect_directory`, `list_templates`, `scaffold_site`, `publish_site`, `site_status`, `stop_site`).

### Paso 2: Inspeccionar la carpeta
```bash
prompt2site inspect <carpeta> --json
```
- Esto analiza los archivos sin modificar nada y devuelve `suggestedTemplate`, `confidence`, `fileCount`, `totalBytes`, `items` y un borrador de `content.json`.
- Templates disponibles:
  - `wasm-games`: colección de juegos y demos WebAssembly (`.wasm`) con cabeceras COOP/COEP automáticas.
  - `photo-wall`: galería fotográfica estilo masonry con visor lightbox.
  - `docs`: visor de documentación con barra lateral para Markdown (`.md`), texto (`.txt`) y PDFs (`.pdf`).
  - `landing`: página de presentación con hero, tarjetas destacadas y CTA.
  - `file-gallery`: explorador universal de archivos con búsqueda, filtro por tipo, vista previa y descarga.

### Paso 3: Confirmar template con el usuario
Mostrale al usuario el resultado de la inspección antes de generar el sitio:
> "Detecté N archivos (X bytes), sugiero el template `T` (confianza: alta/media/baja). ¿Procedo?"

### Paso 4: Generar el sitio con `scaffold`
```bash
prompt2site scaffold <carpeta> [--template <T>] [--force] --json
```
- `scaffold` crea `<carpeta>/site/` copiando los archivos del template, los assets del usuario (`site/assets/` o `site/games/`), el contrato `site/content.json` y la configuración `site/.prompt2site.json`.
- **Nunca modifiques ni borres los archivos originales del usuario fuera de `site/`.**

### Paso 5: Ajustar `site/content.json` (si corresponde)
- Si el usuario pidió un título específico, descripciones personalizadas, tema (`"dark"`, `"light"`, `"auto"`) o un orden particular de items, editá únicamente `site/content.json` respetando su esquema estricto (`version: 1`, `template`, `title`, `description`, `theme`, `items`).
- No agregues claves desconocidas fuera de `items[].extra` (el validador rechaza campos desconocidos).

### Paso 6: Previsualización de publicación (sin `--yes`, código 2)
```bash
prompt2site publish <carpeta> --name <nombre-del-sitio> --json
```
- Sin `--yes`, `prompt2site publish` congela la release, ejecuta el escáner de secretos y devuelve el resumen saliendo con **código 2**.

### Paso 7: Pedir confirmación humana explícita
- Mostrale al usuario el resumen exacto (archivos, tamaño total, modo de túnel, advertencias) y **esperá su aprobación explícita** antes de exponer el sitio a internet.

### Paso 8: Publicar efectivamente (con `--yes`)
Una vez aprobado por el usuario:
```bash
prompt2site publish <carpeta> --name <nombre-del-sitio> --yes --json
```

### Paso 9: Verificar disponibilidad e informar
- Verificá que la URL pública responda:
  ```bash
  curl -I <publicUrl>
  ```
- Entregale al usuario la `publicUrl`, la `localUrl` y recordale que el modo `quick` utiliza una URL temporal de Cloudflare pensada para pruebas.
