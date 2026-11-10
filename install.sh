#!/usr/bin/env sh
set -e

# Script de instalación para selfhost (Linux y macOS)
# Uso: curl -fsSL https://raw.githubusercontent.com/UzielJP/prompt2site/main/install.sh | sh

REPO="${SELFHOST_REPO:-UzielJP/prompt2site}"
VERSION="${SELFHOST_VERSION:-latest}"
INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"

# Si /usr/local/bin no es escribible sin sudo, usar ~/.local/bin
if [ ! -w "$INSTALL_DIR" ]; then
    INSTALL_DIR="$HOME/.local/bin"
    mkdir -p "$INSTALL_DIR"
fi

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"

case "$ARCH" in
    x86_64) ARCH="amd64" ;;
    aarch64|arm64) ARCH="arm64" ;;
    *)
        echo "Error: arquitectura $ARCH no soportada." >&2
        exit 1
        ;;
esac

case "$OS" in
    linux|darwin) ;;
    *)
        echo "Error: sistema operativo $OS no soportado por este script." >&2
        exit 1
        ;;
esac

echo "==> Instalando selfhost ($OS/$ARCH)..."

# Si tenemos go localmente y estamos en el árbol fuente, podemos compilar directo
if [ -f "cmd/selfhost/main.go" ] && command -v go >/dev/null 2>&1; then
    echo "==> Compilando desde el código fuente local..."
    go build -o "$INSTALL_DIR/selfhost" ./cmd/selfhost
else
    TMP_DIR="$(mktemp -d)"
    trap 'rm -rf "$TMP_DIR"' EXIT

    if [ "$VERSION" = "latest" ]; then
        DOWNLOAD_URL="https://github.com/${REPO}/releases/latest/download/selfhost_${OS}_${ARCH}.tar.gz"
    else
        DOWNLOAD_URL="https://github.com/${REPO}/releases/download/${VERSION}/selfhost_${OS}_${ARCH}.tar.gz"
    fi

    echo "==> Descargando desde $DOWNLOAD_URL..."
    if command -v curl >/dev/null 2>&1; then
        curl -fsSL "$DOWNLOAD_URL" -o "$TMP_DIR/selfhost.tar.gz" || {
            echo "Aviso: No se pudo descargar la release empaquetada. Verificá que la release esté publicada en GitHub." >&2
            exit 1
        }
    elif command -v wget >/dev/null 2>&1; then
        wget -qO "$TMP_DIR/selfhost.tar.gz" "$DOWNLOAD_URL" || {
            echo "Aviso: No se pudo descargar la release empaquetada." >&2
            exit 1
        }
    else
        echo "Error: se requiere curl o wget." >&2
        exit 1
    fi

    tar -xzf "$TMP_DIR/selfhost.tar.gz" -C "$TMP_DIR"
    install -m 755 "$TMP_DIR/selfhost" "$INSTALL_DIR/selfhost"
fi

echo "==> selfhost instalado exitosamente en $INSTALL_DIR/selfhost"

# Instalar la skill para agentes detectados
if [ -x "$INSTALL_DIR/selfhost" ]; then
    echo "==> Registrando la skill para agentes de IA..."
    "$INSTALL_DIR/selfhost" install-skill || true
    echo "==> Verificando dependencias con selfhost doctor..."
    "$INSTALL_DIR/selfhost" doctor || true
fi

echo "==> ¡Listo! Ejecutá 'selfhost --help' para comenzar."

