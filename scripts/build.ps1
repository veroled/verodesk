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
Write-Host '=== 3. Compilazione VeroDesk.exe + verodesk-host.exe + verodesk-host-bg.exe ==='
# Client Google "App desktop" per gli screenshot su Drive: il JSON di Google Cloud resta fuori dal repository.
$ldflags = '-s -w'
$googleJson = if ($env:VERODESK_GOOGLE_JSON) { $env:VERODESK_GOOGLE_JSON } else { Join-Path $env:LOCALAPPDATA 'VeroDesk\google-desktop.json' }
if (Test-Path $googleJson) {
  $google = (Get-Content $googleJson -Raw | ConvertFrom-Json).installed
  $pkg = 'verodesk/host-windows/internal/screenshot'
  $ldflags += " -X $pkg.googleClientID=$($google.client_id) -X $pkg.googleClientSecret=$($google.client_secret)"
  Write-Host 'Google Drive: client desktop trovato'
} else {
  Write-Host "AVVISO: manca $googleJson, gli screenshot non potranno andare su Google Drive"
}
go build -ldflags="$ldflags" -o (Join-Path $distDir 'VeroDesk.exe') ./cmd/verodesk-host
Copy-Item (Join-Path $distDir 'VeroDesk.exe') (Join-Path $distDir 'verodesk-host.exe') -Force
go build -ldflags="$ldflags -H=windowsgui" -o (Join-Path $distDir 'verodesk-host-bg.exe') ./cmd/verodesk-host
Pop-Location

foreach ($f in @('VeroDesk.exe','verodesk-host.exe','verodesk-host-bg.exe')) {
  $exe = Get-Item (Join-Path $distDir $f)
  Write-Host ("BUILD OK: {0} ({1:N2} MB)" -f $exe.FullName, ($exe.Length / 1MB))
}
