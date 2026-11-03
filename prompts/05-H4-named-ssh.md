# H4: named y ssh

Ejecutá el hito H4 de PLAN.md (secciones 3 y 9).

Implementá:
- named.go: `cloudflared tunnel run --token ...` (verificá los flags con --help y la documentación oficial), puerto fijo obligatorio, token guardado con 0600 y nunca en logs. Escribí docs/NAMED-TUNNEL.md con la guía paso a paso (cuenta gratuita, dominio en Cloudflare, mapeo hostname -> http://127.0.0.1:PUERTO).
- ssh.go: localhost.run vía el cliente `ssh` del sistema, detección de ssh, extracción de la URL de la salida, y tratar el cambio de dominio como reconexión. Es solo respaldo.
- Orden de respaldo configurable entre modos, integrado al supervisor.

Tests con simuladores. Criterio de salida: si el túnel principal falla repetidamente, el supervisor cae al respaldo y `status` muestra la URL nueva.
