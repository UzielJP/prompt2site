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
