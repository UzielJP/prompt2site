# Script de instalación para selfhost (Windows)
# Uso en PowerShell:
#   irm https://raw.githubusercontent.com/UzielJP/prompt2site/main/install.ps1 | iex

$ErrorActionPreference = 'Stop'

$Repo = if ($env:SELFHOST_REPO) { $env:SELFHOST_REPO } else { "UzielJP/prompt2site" }
$Version = if ($env:SELFHOST_VERSION) { $env:SELFHOST_VERSION } else { "latest" }

$Arch = switch ($env:PROCESSOR_ARCHITECTURE) {
    "AMD64" { "amd64" }
    "ARM64" { "arm64" }
    default { throw "Arquitectura no soportada: $env:PROCESSOR_ARCHITECTURE" }
}

$InstallDir = Join-Path $env:LOCALAPPDATA "Programs\selfhost"
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
$TargetExe = Join-Path $InstallDir "selfhost.exe"

Write-Host "==> Instalando selfhost para Windows ($Arch)..." -ForegroundColor Cyan

if ((Test-Path "cmd\selfhost\main.go") -and (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Host "==> Compilando desde el código fuente local..." -ForegroundColor Yellow
    go build -o $TargetExe ./cmd/selfhost
} else {
    $TempDir = Join-Path $env:TEMP "selfhost-install-$(Get-Random)"
    New-Item -ItemType Directory -Force -Path $TempDir | Out-Null
    try {
        $ZipUrl = if ($Version -eq "latest") {
            "https://github.com/$Repo/releases/latest/download/selfhost_windows_$Arch.zip"
        } else {
            "https://github.com/$Repo/releases/download/$Version/selfhost_windows_$Arch.zip"
        }
        $ZipPath = Join-Path $TempDir "selfhost.zip"
        Write-Host "==> Descargando $ZipUrl..." -ForegroundColor Cyan
        Invoke-WebRequest -Uri $ZipUrl -OutFile $ZipPath
        Expand-Archive -Path $ZipPath -DestinationPath $TempDir -Force
        Copy-Item -Path (Join-Path $TempDir "selfhost.exe") -Destination $TargetExe -Force
    } finally {
        Remove-Item -Recurse -Force $TempDir -ErrorAction SilentlyContinue
    }
}

Write-Host "==> Binario instalado en: $TargetExe" -ForegroundColor Green

# Agregar al PATH del usuario si no está presente
$UserPath = [Environment]::GetEnvironmentVariable("Path", [EnvironmentVariableTarget]::User)
if ($UserPath -notlike "*$InstallDir*") {
    Write-Host "==> Agregando $InstallDir al PATH del usuario..." -ForegroundColor Yellow
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", [EnvironmentVariableTarget]::User)
    $env:Path = "$env:Path;$InstallDir"
}

# Registrar la skill e invocar doctor
Write-Host "==> Registrando la skill para agentes detectados..." -ForegroundColor Cyan
& $TargetExe install-skill
Write-Host "==> Ejecutando chequeo inicial de doctor..." -ForegroundColor Cyan
& $TargetExe doctor

Write-Host "`n==> ¡Instalación completa! Podés ejecutar 'selfhost --help' en tu terminal." -ForegroundColor Green

