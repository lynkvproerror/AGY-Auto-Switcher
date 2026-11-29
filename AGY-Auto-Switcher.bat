@echo off
setlocal
chcp 65001 >nul

set "REPO=%~dp0"
if "%REPO:~-1%"=="\" set "REPO=%REPO:~0,-1%"

powershell.exe -NoLogo -NoProfile -WindowStyle Hidden -ExecutionPolicy Bypass -Command ^
  "$repo = '%REPO%'; " ^
  "Get-Process -Name 'AS_Auto_Switcher_SafeSandbox','AS_Auto_Switcher','AS_Auto_Switcher_Pro','AS-OAuth-Booster' -ErrorAction SilentlyContinue | Stop-Process -Force; " ^
  "$proExe = Join-Path $repo 'release_pkg\bin\AGY_Auto_Switcher_Pro.exe'; " ^
  "$boosterExe = Join-Path $repo 'AGY-OAuth-Booster.exe'; " ^
  "$isAdmin = ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator); " ^
  "$proRunning = @(Get-Process -Name 'AGY_Auto_Switcher_Pro' -ErrorAction SilentlyContinue); " ^
  "if ($proRunning.Count -gt 0 -and -not $isAdmin) { " ^
  "  $stuckMedium = $false; " ^
  "  try { $null = $proRunning[0].MainModule; $stuckMedium = $true } catch { $stuckMedium = $false }; " ^
  "  if ($stuckMedium) { $proRunning | Stop-Process -Force -ErrorAction SilentlyContinue; Start-Sleep -Milliseconds 300; $proRunning = @() } " ^
  "}; " ^
  "if ($proRunning.Count -eq 0) { " ^
  "  Get-Process -Name 'AGY-OAuth-Booster' -ErrorAction SilentlyContinue | Stop-Process -Force; " ^
  "  & $boosterExe --production --prepare-pro | Out-Null; " ^
  "}; " ^
  "$runningBooster = Get-Process -Name 'AGY-OAuth-Booster' -ErrorAction SilentlyContinue; " ^
  "if (-not $runningBooster) { Start-Process -FilePath $boosterExe -ArgumentList '--production', '--no-browser' -WorkingDirectory $repo -WindowStyle Hidden | Out-Null; Start-Sleep -Milliseconds 350 }; " ^
  "if ($proRunning.Count -eq 0) { " ^
  "  if ($isAdmin) { " ^
  "    Start-Process -FilePath $proExe -WorkingDirectory $repo " ^
  "  } else { " ^
  "    try { Start-Process -FilePath $proExe -WorkingDirectory $repo -Verb RunAs -ErrorAction Stop } catch { Start-Process -FilePath $proExe -WorkingDirectory $repo } " ^
  "  } " ^
  "}"

endlocal
