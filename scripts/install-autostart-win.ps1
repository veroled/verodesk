param(
  [string]$Signaling = 'wss://desk.verotek.io/ws',
  [string]$PIN = '',
  [string]$Bitrate = '10M',
  [int]$FPS = 60
)

if (-not $PIN) {
  $PIN = -join (1..6 | ForEach-Object { Get-Random -Minimum 0 -Maximum 10 })
  Write-Host "PIN generato casualmente: $PIN" -ForegroundColor Cyan
}

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$srcExe = Join-Path $root 'dist\verodesk-host-bg.exe'
if (-not (Test-Path $srcExe)) {
  throw "Binario non trovato: $srcExe. Eseguire prima .\scripts\build.ps1"
}

$installDir = Join-Path $env:LOCALAPPDATA 'VeroDesk'
New-Item -ItemType Directory -Path $installDir -Force | Out-Null

$destExe = Join-Path $installDir 'verodesk-host-bg.exe'
$cfgFile = Join-Path $installDir 'config.json'
$logFile = Join-Path $installDir 'host.log'

# Ferma eventuale istanza precedente in esecuzione
Get-Process -Name 'verodesk-host-bg' -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep -Milliseconds 600

Copy-Item -LiteralPath $srcExe -Destination $destExe -Force

$cfg = [ordered]@{
  signaling = $Signaling
  pin       = $PIN
  bitrate   = $Bitrate
  fps       = $FPS
  local     = $false
  logFile   = $logFile
}
$json = $cfg | ConvertTo-Json -Depth 4
[System.IO.File]::WriteAllText($cfgFile, $json, [System.Text.UTF8Encoding]::new($false))

# Regola Firewall dedicata al binario installato
$ruleName = 'VeroDesk Host (Autostart)'
if (-not (Get-NetFirewallRule -DisplayName $ruleName -ErrorAction SilentlyContinue)) {
  New-NetFirewallRule -DisplayName $ruleName -Direction Inbound -Action Allow -Program $destExe -Profile Any | Out-Null
}

# Registra Attività Pianificata all'accesso utente (privilegi elevati + auto-restart silenzioso)
$taskName = 'VeroDesk Host'
$action = New-ScheduledTaskAction -Execute $destExe -Argument "--config `"$cfgFile`"" -WorkingDirectory $installDir
$trigger = New-ScheduledTaskTrigger -AtLogOn -User "$env:USERDOMAIN\$env:USERNAME"
$principal = New-ScheduledTaskPrincipal -UserId "$env:USERDOMAIN\$env:USERNAME" -LogonType Interactive -RunLevel Highest
$settings = New-ScheduledTaskSettingsSet `
  -AllowStartIfOnBatteries `
  -DontStopIfGoingOnBatteries `
  -StartWhenAvailable `
  -RestartCount 999 `
  -RestartInterval (New-TimeSpan -Minutes 1) `
  -ExecutionTimeLimit ([TimeSpan]::Zero) `
  -MultipleInstances IgnoreNew

Register-ScheduledTask -TaskName $taskName -Action $action -Trigger $trigger -Principal $principal -Settings $settings -Force | Out-Null
Start-ScheduledTask -TaskName $taskName
Start-Sleep -Seconds 3

$proc = Get-Process -Name 'verodesk-host-bg' -ErrorAction SilentlyContinue
$task = Get-ScheduledTask -TaskName $taskName
Write-Host "TASK: $($task.TaskName) | State=$($task.State)"
Write-Host "PROC: $(if ($proc) { "ATTIVO (PID $($proc.Id))" } else { 'NON AVVIATO' })"
if (Test-Path $logFile) {
  Write-Host '--- Ultime righe host.log ---'
  Get-Content $logFile -Tail 8
}

