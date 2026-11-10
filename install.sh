#!/usr/bin/env sh
set -e

# Script de instalación para prompt2site (Linux y macOS)
# Uso: curl -fsSL https://raw.githubusercontent.com/UzielJP/prompt2site/main/install.sh | sh

REPO="${PROMPT2SITE_REPO:-UzielJP/prompt2site}"
VERSION="${PROMPT2SITE_VERSION:-latest}"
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

echo "==> Instalando prompt2site ($OS/$ARCH)..."

GO_BIN=""
if command -v go >/dev/null 2>&1; then
    GO_BIN="go"
elif [ -x "/usr/local/go/bin/go" ]; then
    GO_BIN="/usr/local/go/bin/go"
elif [ -x "$HOME/sdk/go/bin/go" ]; then
    GO_BIN="$HOME/sdk/go/bin/go"
fi

# Si tenemos go localmente y estamos en el árbol fuente, podemos compilar directo
if [ -f "cmd/prompt2site/main.go" ] && [ -n "$GO_BIN" ]; then
    echo "==> Compilando desde el código fuente local..."
    "$GO_BIN" build -o "$INSTALL_DIR/prompt2site" ./cmd/prompt2site
else
    TMP_DIR="$(mktemp -d)"
    trap 'rm -rf "$TMP_DIR"' EXIT

    if [ "$VERSION" = "latest" ]; then
        DOWNLOAD_URL="https://github.com/${REPO}/releases/latest/download/prompt2site_${OS}_${ARCH}.tar.gz"
    else
        DOWNLOAD_URL="https://github.com/${REPO}/releases/download/${VERSION}/prompt2site_${OS}_${ARCH}.tar.gz"
    fi

    echo "==> Descargando desde $DOWNLOAD_URL..."
    if command -v curl >/dev/null 2>&1; then
        curl -fsSL "$DOWNLOAD_URL" -o "$TMP_DIR/prompt2site.tar.gz" || {
            echo "Aviso: No se pudo descargar la release empaquetada. Verificá que la release esté publicada en GitHub." >&2
            exit 1
        }
    elif command -v wget >/dev/null 2>&1; then
        wget -qO "$TMP_DIR/prompt2site.tar.gz" "$DOWNLOAD_URL" || {
            echo "Aviso: No se pudo descargar la release empaquetada." >&2
            exit 1
        }
    else
        echo "Error: se requiere curl o wget." >&2
        exit 1
    fi

    tar -xzf "$TMP_DIR/prompt2site.tar.gz" -C "$TMP_DIR"
    install -m 755 "$TMP_DIR/prompt2site" "$INSTALL_DIR/prompt2site"
fi

echo "==> prompt2site instalado exitosamente en $INSTALL_DIR/prompt2site"

# Instalar la skill, verificar dependencias y activar autostart
if [ -x "$INSTALL_DIR/prompt2site" ]; then
    echo "==> Registrando la skill para agentes de IA..."
    "$INSTALL_DIR/prompt2site" install-skill || true
    echo "==> Verificando e instalando dependencias con prompt2site doctor --fix..."
    "$INSTALL_DIR/prompt2site" doctor --fix || true
    echo "==> Activando inicio automático del demonio..."
    "$INSTALL_DIR/prompt2site" autostart on || true
fi

echo "==> ¡Listo! Ejecutá 'prompt2site --help' para comenzar."

