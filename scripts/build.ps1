$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$hostDir = Join-Path $root 'apps\host-windows'
$sigDir = Join-Path $root 'apps\signaling'
$distDir = Join-Path $root 'dist'

Write-Host '=== 1. Test Signaling ==='
Push-Location $sigDir
npm test
Pop-Location

Write-Host '=== 2. Go Mod Tidy & Test Host Windows ==='
Push-Location $hostDir
go mod tidy
go test -v ./...
New-Item -ItemType Directory -Path $distDir -Force | Out-Null
Write-Host '=== 3. Compilazione verodesk-host.exe (console) + verodesk-host-bg.exe (silenzioso) ==='
go build -ldflags="-s -w" -o (Join-Path $distDir 'verodesk-host.exe') ./cmd/verodesk-host
go build -ldflags="-s -w -H=windowsgui" -o (Join-Path $distDir 'verodesk-host-bg.exe') ./cmd/verodesk-host
Pop-Location

foreach ($f in @('verodesk-host.exe','verodesk-host-bg.exe')) {
  $exe = Get-Item (Join-Path $distDir $f)
  Write-Host ("BUILD OK: {0} ({1:N2} MB)" -f $exe.FullName, ($exe.Length / 1MB))
}
