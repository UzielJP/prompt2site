# Decisiones

Decisiones tomadas durante la implementación. Regla (PLAN.md): ante dudas
menores, decidir y registrar acá.

## H0

- **Módulo Go: `selfhost`** (aún no hay URL de repositorio; no se inventa una).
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
- **La config de `.selfhost.json` se lee del source en `publish`** y se pasa
  al servidor en memoria: el archivo queda excluido de la release y el
  servidor nunca lo sirve.
- **Swap atómico con renombrado** (`current` → `r-<fecha>`, staging →
  `current`) en lugar de symlinks, que en Windows requieren privilegios.
- **Retención: últimas 3 releases** archivadas (`r-*`).
- **Estado en H1**: el directorio de releases ya vive bajo el directorio de
  estado (`state.Dir()`); el `state.json` completo llega en H3.
