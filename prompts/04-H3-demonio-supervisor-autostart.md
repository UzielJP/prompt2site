# H3: Demonio + supervisor + autostart

Ejecutá el hito H3 de PLAN.md (secciones 5, 7 y 9).

Implementá:
- internal/daemon: API HTTP local solo en 127.0.0.1 con token aleatorio; la CLI le habla por ahí. Ciclo de vida y cierre limpio (terminar todo el árbol de procesos hijos, en Windows también).
- internal/state: state.json en ~/.selfhost/ con permisos 0600 (sitios, puertos, modo, releases, PIDs). Nunca loguear tokens.
- internal/supervisor: exactamente la lógica de la sección 7 (chequeo cada 20 s, reinicio de servidor máx. 3 veces en 5 min, reinicio de túnel tras 3 fallos públicos, backoff 5 s x 2^n con tope 5 min y jitter, fallback quick -> ssh, detección de suspensión/reanudación por salto de reloj).
- Reconciliación al arrancar: leer state.json, matar huérfanos por PID y nombre, relanzar sitios activos.
- `status`, `logs`, `stop <sitio>` y `stop --all`.
- internal/autostart: Windows (schtasks al iniciar sesión), macOS (LaunchAgent con RunAtLoad y KeepAlive), Linux (systemd --user, con nota sobre linger). Verificá cada comando con la documentación oficial antes de usarlo.

Tests con Tunnel simulado y reloj falso: caída del túnel, caída del servidor, rotación, backoff, reanudación, reconciliación y huérfanos.
