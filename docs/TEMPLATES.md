# Sistema de Templates en `prompt2site`

`prompt2site` incluye un motor de inspección y scaffolding determinista con **5 templates embebidos** (`go:embed`) en el binario. Permite generar un sitio web completo dentro de `<carpeta>/site/` sin conexión a internet, sin pasos de compilación (`npm`/`node`) y sin requerir IA.

---

## 1. Flujo de trabajo

```bash
# 1. Inspeccionar la carpeta y ver el template sugerido
prompt2site inspect ./mis-archivos

# 2. Generar site/ con el template auto-detectado (o forzar uno con --template)
prompt2site scaffold ./mis-archivos
# o p. ej.: prompt2site scaffold ./mis-archivos --template photo-wall --force

# 3. Previsualizar qué se va a exponer (sale con código 2 sin --yes)
prompt2site publish ./mis-archivos --name mi-sitio

# 4. Publicar con confirmación explícita
prompt2site publish ./mis-archivos --name mi-sitio --yes
```

---

## 2. Catálogo de templates

| Template | Cuándo se sugiere (`inspect`) | Qué genera y cómo funciona |
|---|---|---|
| `wasm-games` | ≥1 archivo `.wasm` (confianza `high`) | Catálogo de juegos/demos WebAssembly con tarjetas, ícono gamepad de fallback, reproductor integrado y `.prompt2site.json` con cabeceras `COOP`/`COEP` para `SharedArrayBuffer`. Copia los assets a `site/games/`. |
| `photo-wall` | ≥80% imágenes (`.jpg`, `.png`, `.webp`, `.gif`, `.avif`, `.heic`, `.bmp`, `.svg`) | Galería fotográfica estilo masonry (CSS columns), carga diferida (`loading="lazy"`), contador de fotos y visor lightbox con navegación por teclado (`←`, `→`, `Esc`). |
| `docs` | ≥80% documentos `.md` o `.txt` | Visor de documentación con barra lateral filtrable. Renderiza Markdown a HTML en el cliente (sin dependencias externas), muestra `.txt` en `<pre>` e incrusta `.pdf` en `<iframe>`. |
| `landing` | ≤5 archivos combinando imágenes y texto | Página de presentación con sección Hero, tarjetas de características mapeadas desde `content.json` y llamada a la acción (CTA). |
| `file-gallery` | Mezcla de PDFs, imágenes, documentos, ZIPs, audio o video (o comodín por defecto) | Explorador universal de archivos con búsqueda por nombre, filtro por tipo, conmutador de vista (grilla/lista), descarga directa y modal de vista previa inline. |

Todos los templates comparten `_shared/reset.css` y `_shared/utils.js`, son **responsivos (mobile-first)**, accesibles por teclado y soportan **modo oscuro/claro** automático (`prefers-color-scheme`) más botón de cambio manual.

---

## 3. Contrato `site/content.json`

Todos los templates consumen `./content.json` al cargar en el navegador. El esquema se valida de forma estricta con `json.Decoder.DisallowUnknownFields()` (cualquier clave desconocida en el nivel raíz o en un item produce un error de validación).

```json
{
  "version": 1,
  "template": "wasm-games",
  "title": "Mis juegos WebAssembly",
  "description": "Colección personal de demos WASM",
  "theme": "dark",
  "items": [
    {
      "id": "doom",
      "name": "Doom",
      "description": "FPS clásico",
      "entry": "games/doom/index.html",
      "thumb": "games/doom.png",
      "type": "wasm",
      "extra": {
        "size": 4194304,
        "extension": ".wasm"
      }
    }
  ]
}
```

### Campos de `content.json`

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `version` | `int` | Sí | Siempre `1`. |
| `template` | `string` | Sí | Nombre del template (`wasm-games`, `photo-wall`, `docs`, `landing`, `file-gallery`). |
| `title` | `string` | Sí | Título principal del sitio. |
| `description` | `string` | No | Subtítulo o descripción general. |
| `theme` | `string` | No | `"dark"`, `"light"` o `"auto"` (por defecto `"auto"`). |
| `items` | `array` | Sí | Lista de elementos del sitio (puede ser `[]` en `landing`). |
| `items[].id` | `string` | Sí | Identificador único (slug). |
| `items[].name` | `string` | Sí | Nombre visible del elemento. |
| `items[].entry` | `string` | No* | Ruta relativa dentro de `site/` al archivo principal (obligatorio en `wasm-games`, `photo-wall`, `docs`, `file-gallery`). |
| `items[].thumb` | `string` | No | Ruta relativa dentro de `site/` a la miniatura. |
| `items[].type` | `string` | No | Uno de: `"wasm"`, `"image"`, `"pdf"`, `"doc"`, `"audio"`, `"video"`, `"markdown"`, `"data"`, `"other"`. |
| `items[].extra` | `object` | No | Mapa libre de metadatos adicionales (`size`, `extension`, `html`, etc.). |

---

## 4. Cómo agregar o modificar un template

1. Creá una carpeta bajo `templates/<nombre-del-template>/` con:
   - `template.json` (metadatos: `name`, `version: 1`, `displayName`, `description`, `triggers`, `requiredItemFields`, `prompt2siteConfig`).
   - `index.html` (debe enlazar `./reset.css`, `./style.css`, `./utils.js` y `./app.js`).
   - `style.css` (estilos específicos usando las variables CSS de `reset.css`).
   - `app.js` (consume `Prompt2siteUtils.loadContent()`).
2. Agregá el directorio a la directiva `//go:embed` en `templates/embed.go`.
3. Ejecutá `go test ./internal/templates/... ./internal/scaffold/...` para verificar que el contrato y el validador post-scaffold pasen en verde.
