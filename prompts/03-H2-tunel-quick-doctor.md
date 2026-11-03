# H2: Túnel quick + doctor

Ejecutá el hito H2 de PLAN.md (secciones 3 y 9).

Implementá:
- La interfaz Tunnel en internal/tunnel.
- quick.go: lanzar `cloudflared tunnel --url http://127.0.0.1:PUERTO`, parsear la URL *.trycloudflare.com de su salida y esperar a que resuelva y responda. Si la red bloquea QUIC, probar --protocol http2 (verificá primero que el flag exista con --help).
- binary.go: detectar cloudflared en el PATH y, si falta, descargarlo SOLO desde las releases oficiales de Cloudflare en GitHub, verificando checksum (investigá cómo se publican y anotalo en docs/DECISIONS.md).
- `selfhost doctor [--fix]`: revisa cloudflared, ssh, puertos y permisos; --fix descarga cloudflared.
- Cada vez que se use el modo quick, la CLI debe avisar que es URL temporal y solo para pruebas.

Tests con un cloudflared simulado (un script/binario falso que imprima una URL) para no depender de la red. Dejame indicado cómo probar a mano con el binario real, y esperá mi OK antes de publicar nada a internet.
