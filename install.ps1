# Script de instalación para prompt2site (Windows)
# Uso en PowerShell:
#   irm https://raw.githubusercontent.com/UzielJP/prompt2site/main/install.ps1 | iex

$ErrorActionPreference = 'Stop'

$Repo = if ($env:PROMPT2SITE_REPO) { $env:PROMPT2SITE_REPO } else { "UzielJP/prompt2site" }
$Version = if ($env:PROMPT2SITE_VERSION) { $env:PROMPT2SITE_VERSION } else { "latest" }

$Arch = switch ($env:PROCESSOR_ARCHITECTURE) {
    "AMD64" { "amd64" }
    "ARM64" { "arm64" }
    default { throw "Arquitectura no soportada: $env:PROCESSOR_ARCHITECTURE" }
}

$InstallDir = Join-Path $env:LOCALAPPDATA "Programs\prompt2site"
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
$TargetExe = Join-Path $InstallDir "prompt2site.exe"

Write-Host "==> Instalando prompt2site para Windows ($Arch)..." -ForegroundColor Cyan

$GoBin = $null
if (Get-Command go -ErrorAction SilentlyContinue) {
    $GoBin = "go"
} elseif (Test-Path "$env:USERPROFILE\sdk\go\bin\go.exe") {
    $GoBin = "$env:USERPROFILE\sdk\go\bin\go.exe"
} elseif (Test-Path "C:\Program Files\Go\bin\go.exe") {
    $GoBin = "C:\Program Files\Go\bin\go.exe"
}

if ((Test-Path "cmd\prompt2site\main.go") -and $GoBin) {
    Write-Host "==> Compilando desde el código fuente local..." -ForegroundColor Yellow
    & $GoBin build -o $TargetExe ./cmd/prompt2site
} else {
    $TempDir = Join-Path $env:TEMP "prompt2site-install-$(Get-Random)"
    New-Item -ItemType Directory -Force -Path $TempDir | Out-Null
    try {
        $ZipUrl = if ($Version -eq "latest") {
            "https://github.com/$Repo/releases/latest/download/prompt2site_windows_$Arch.zip"
        } else {
            "https://github.com/$Repo/releases/download/$Version/prompt2site_windows_$Arch.zip"
        }
        $ZipPath = Join-Path $TempDir "prompt2site.zip"
        Write-Host "==> Descargando $ZipUrl..." -ForegroundColor Cyan
        Invoke-WebRequest -Uri $ZipUrl -OutFile $ZipPath
        Expand-Archive -Path $ZipPath -DestinationPath $TempDir -Force
        Copy-Item -Path (Join-Path $TempDir "prompt2site.exe") -Destination $TargetExe -Force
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

# Registrar la skill, verificar/descargar dependencias y activar autostart
Write-Host "==> Registrando la skill para agentes detectados..." -ForegroundColor Cyan
& $TargetExe install-skill
Write-Host "==> Verificando e instalando dependencias con doctor --fix..." -ForegroundColor Cyan
& $TargetExe doctor --fix
Write-Host "==> Activando inicio automático del demonio..." -ForegroundColor Cyan
& $TargetExe autostart on

Write-Host "`n==> ¡Instalación completa! Podés ejecutar 'prompt2site --help' en tu terminal." -ForegroundColor Green

