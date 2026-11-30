@echo off
setlocal
chcp 65001 >nul

set "REPO=%~dp0"
if "%REPO:~-1%"=="\" set "REPO=%REPO:~0,-1%"

powershell.exe -NoLogo -NoProfile -WindowStyle Hidden -ExecutionPolicy Bypass -Command ^
  "$repo = '%REPO%'; " ^
  "Get-Process -Name 'AS_Auto_Switcher_SafeSandbox','AS_Auto_Switcher','AS_Auto_Switcher_Pro','AGY_Auto_Switcher_Pro','AS-OAuth-Booster' -ErrorAction SilentlyContinue | Stop-Process -Force; " ^
  "$boosterExe = Join-Path $repo 'AGY-OAuth-Booster.exe'; " ^
  "$runningBooster = Get-Process -Name 'AGY-OAuth-Booster' -ErrorAction SilentlyContinue; " ^
  "if ($runningBooster) { " ^
  "  & $boosterExe --production --app-window | Out-Null " ^
  "} else { " ^
  "  Start-Process -FilePath $boosterExe -ArgumentList '--production', '--app-window' -WorkingDirectory $repo -WindowStyle Hidden | Out-Null " ^
  "}"

endlocal
