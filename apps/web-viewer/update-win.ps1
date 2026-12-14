# VeroDesk Host Windows - Installazione e Aggiornamento rapido 1-riga
# Uso: irm https://desk.verotek.io/update-win.ps1 | iex
$ErrorActionPreference = 'Stop'
$d = Join-Path $env:LOCALAPPDATA 'VeroDesk'
New-Item -ItemType Directory -Path $d -Force | Out-Null

Write-Host '=== VeroDesk Host - Installazione / Aggiornamento Windows ==='
Get-Process -Name 'verodesk-host-bg','verodesk-host' -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep -Milliseconds 700

$zip = Join-Path $d 'upd.zip'
Write-Host 'Download ultima versione da desk.verotek.io...'
Invoke-WebRequest -Uri 'https://desk.verotek.io/download/VeroDesk-Windows-x64.zip' -OutFile $zip -UseBasicParsing
Expand-Archive -Path $zip -DestinationPath $d -Force
Remove-Item $zip -Force -ErrorAction SilentlyContinue

# Verifica FFmpeg (o installa automaticamente via WinGet se assente)
$ff = (Get-Command ffmpeg -ErrorAction SilentlyContinue).Source
if (-not $ff) {
  $cand = Join-Path $env:LOCALAPPDATA 'Microsoft\WinGet\Links\ffmpeg.exe'
  if (Test-Path $cand) { $ff = $cand }
}
if (-not $ff) {
  $wg = Get-Command winget -ErrorAction SilentlyContinue
  if ($wg) {
    Write-Host 'FFmpeg non trovato: installazione automatica via WinGet...'
    winget install -e --id Gyan.FFmpeg --accept-source-agreements --accept-package-agreements --silent | Out-Null
    $cand = Join-Path $env:LOCALAPPDATA 'Microsoft\WinGet\Links\ffmpeg.exe'
    if (Test-Path $cand) { $ff = $cand }
  }
}
if ($ff) {
  Write-Host "FFmpeg OK: $ff"
} else {
  Write-Host 'AVVISO: FFmpeg non trovato. Esegui: winget install Gyan.FFmpeg' -ForegroundColor Yellow
}

$gpus = (Get-CimInstance Win32_VideoController | Select-Object -ExpandProperty Name) -join ' | '
Write-Host "GPU rilevata: $gpus"

# Regola Firewall dedicata (se eseguito come Amministratore)
$destExe = Join-Path $d 'verodesk-host-bg.exe'
$cfgFile = Join-Path $d 'config.json'
$logFile = Join-Path $d 'host.log'
if (-not (Test-Path $cfgFile)) {
  $randPin = -join (1..6 | ForEach-Object { Get-Random -Minimum 0 -Maximum 10 })
  $cfgObj = [ordered]@{
    signaling = 'wss://desk.verotek.io/ws'
    pin       = $randPin
    bitrate   = '10M'
    fps       = 60
    local     = $false
    logFile   = $logFile
  }
  [System.IO.File]::WriteAllText($cfgFile, ($cfgObj | ConvertTo-Json -Depth 4), [System.Text.UTF8Encoding]::new($false))
  Write-Host "PIN personale generato automaticamente: $randPin (modificabile in $cfgFile)" -ForegroundColor Cyan
}

try {
  $ruleName = 'VeroDesk Host (Autostart)'
  if (-not (Get-NetFirewallRule -DisplayName $ruleName -ErrorAction SilentlyContinue)) {
    New-NetFirewallRule -DisplayName $ruleName -Direction Inbound -Action Allow -Program $destExe -Profile Any | Out-Null
  }
} catch {}

# Avvia o registra Scheduled Task 'VeroDesk Host'
$taskName = 'VeroDesk Host'
$task = Get-ScheduledTask -TaskName $taskName -ErrorAction SilentlyContinue
if ($task) {
  Start-ScheduledTask -TaskName $taskName
} else {
  try {
    $action = New-ScheduledTaskAction -Execute $destExe -Argument "--config `"$cfgFile`"" -WorkingDirectory $d
    $trigger = New-ScheduledTaskTrigger -AtLogOn -User "$env:USERDOMAIN\$env:USERNAME"
    $principal = New-ScheduledTaskPrincipal -UserId "$env:USERDOMAIN\$env:USERNAME" -LogonType Interactive -RunLevel Highest
    $settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -StartWhenAvailable -RestartCount 999 -RestartInterval (New-TimeSpan -Minutes 1) -ExecutionTimeLimit ([TimeSpan]::Zero) -MultipleInstances IgnoreNew
    Register-ScheduledTask -TaskName $taskName -Action $action -Trigger $trigger -Principal $principal -Settings $settings -Force | Out-Null
    Start-ScheduledTask -TaskName $taskName
  } catch {
    Start-Process -FilePath $destExe -ArgumentList @('--config', $cfgFile) -WindowStyle Hidden
  }
}

Start-Sleep -Seconds 3
$proc = Get-Process -Name 'verodesk-host-bg' -ErrorAction SilentlyContinue
Write-Host ("STATO: " + $(if ($proc) { "ATTIVO (PID $($proc.Id))" } else { 'NON AVVIATO' }))
if (Test-Path $logFile) {
  Write-Host '--- Ultime righe host.log ---'
  Get-Content $logFile -Tail 12
}
