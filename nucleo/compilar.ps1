# Compila el núcleo para Windows y Android arm64 (versión 1.2.0).
# Uso: powershell -ExecutionPolicy Bypass -File compilar.ps1
# La salida de Windows va a build\nucleo-nuevo.exe: build\nucleo.exe puede estar en uso.
# Android arm de 32 bits queda pendiente.
$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath $PSScriptRoot

$go   = 'C:\Users\Usuario\tools\go\bin\go.exe'
$ndk  = 'C:\Users\Usuario\Android\sdk\ndk\28.2.13676358\toolchains\llvm\prebuilt\windows-x86_64\bin'
$ccA64 = Join-Path $ndk 'aarch64-linux-android24-clang.cmd'
$version = '1.2.0'
$flagsLd = "-s -w -X main.versionApp=$version"

New-Item -ItemType Directory -Force -Path 'build\android\arm64-v8a' | Out-Null

function Invoke-Go {
    param([string[]]$Argumentos)
    & $go @Argumentos
    if ($LASTEXITCODE -ne 0) { throw "go $($Argumentos -join ' ') falló (código $LASTEXITCODE)" }
}

# 1. Windows amd64 (sin cgo)
Write-Host "== Windows amd64 (núcleo $version)" -ForegroundColor Cyan
$env:GOOS = 'windows'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
Invoke-Go @('build', "-ldflags=$flagsLd", '-trimpath', '-o', 'build\nucleo-nuevo.exe', '.')

# 2. Android arm64: primero sin cgo; si el enlazado falla, con cgo y el clang del NDK
Write-Host '== Android arm64' -ForegroundColor Cyan
$env:GOOS = 'android'; $env:GOARCH = 'arm64'; $env:GOARM = ''
$env:CGO_ENABLED = '0'
$salida = 'build\android\arm64-v8a\libnucleo.so'
& $go build "-ldflags=$flagsLd" -trimpath -o $salida .
if ($LASTEXITCODE -ne 0) {
    Write-Host 'Sin cgo falló; reintentando con CGO_ENABLED=1 y clang del NDK' -ForegroundColor Yellow
    $env:CGO_ENABLED = '1'; $env:CC = $ccA64
    Invoke-Go @('build', "-ldflags=$flagsLd", '-trimpath', '-o', $salida, '.')
    Remove-Item Env:CC -ErrorAction SilentlyContinue
}

# Limpiar el entorno de compilación
foreach ($v in 'GOOS', 'GOARCH', 'GOARM', 'CGO_ENABLED', 'CC') {
    Remove-Item "Env:$v" -ErrorAction SilentlyContinue
}

Write-Host '== Tamaños' -ForegroundColor Cyan
Get-ChildItem -Recurse -File -Path build -Include *.exe, *.so | ForEach-Object {
    '{0,-60} {1,8:N2} MB' -f $_.FullName, ($_.Length / 1MB)
}
