# H1: Servidor + release

Ejecutá el hito H1 de PLAN.md (secciones 6, 8 y 9).

Implementá internal/server:
- Servidor estático solo en 127.0.0.1.
- Solo GET/HEAD, anti path traversal (incluyendo %2e%2e) y anti symlinks (EvalSymlinks + verificar que queda dentro de la raíz).
- MIME correctos, incluido application/wasm. Soporte de Range y ETag.
- Modos SPA y cleanUrls, y cabeceras personalizadas desde .selfhost.json, con validación estricta (claves desconocidas = error claro). .selfhost.json nunca se sirve.
- Cabeceras por defecto: X-Content-Type-Options: nosniff y Referrer-Policy.
- Límites de conexiones y timeouts.

Implementá internal/release:
- Copia congelada de <carpeta>/site/, excluyendo node_modules, .git, .env*, .selfhost*, dotfiles y archivos sobre un tamaño límite configurable.
- Escáner de secretos (claves de API, BEGIN PRIVATE KEY, .env copiados): bloquea y muestra hallazgos; solo se salta con una bandera explícita.
- Swap atómico de release y retención de las últimas 3.

Conectá `selfhost publish` para que sirva la carpeta en local (sin túnel todavía). Sin --yes, mostrar el resumen de lo que se expondrá y salir con código 2.

Tests obligatorios: traversal (../, %2e%2e, symlinks), dotfiles, MIME, Range, SPA, cabeceras, escáner de secretos, swap atómico.
