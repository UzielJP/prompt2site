# selfhost

Publica una carpeta de tu PC como sitio web con un solo binario: `selfhost`
arma la release, la sirve en local, la expone con un túnel y un demonio la
mantiene viva (reinicia servidor y túnel, y vuelve a levantarla tras reiniciar).

**Estado:** en construcción. Progreso en [docs/PROGRESS.md](docs/PROGRESS.md);
el plan completo está en [PLAN.md](PLAN.md).

## Qué es y qué no es

- **Es:** un binario + una skill para agentes de IA. El agente arma el sitio
  en `<carpeta>/site/` y ejecuta `selfhost publish`.
- **No es:** hosting, relay ni cliente de escritorio. El sitio se sirve
  **desde tu PC**; `selfhost` solo mantiene el proceso y el túnel.
- El modo `quick` usa Quick Tunnels de Cloudflare, pensados **solo para
  pruebas** (URL temporal). Para una URL estable usá el modo `named`.

## Compilar y probar

```sh
go build ./...
go vet ./...
go test ./...
```

## Licencia

AGPL-3.0. Ver [LICENSE](LICENSE) y [NOTICE](NOTICE).
