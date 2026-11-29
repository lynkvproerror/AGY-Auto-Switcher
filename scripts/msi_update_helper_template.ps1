param()
$ErrorActionPreference = 'Continue'
$ParentPid = %d
$StagedMsi = '%s'
$TempLog = '%s'
$InstallRoot = '%s'
$ExePath = '%s'
$MsiExecExe = '%s'
$WaitTimeoutSec = %d

$deadline = [DateTime]::UtcNow.AddSeconds($WaitTimeoutSec)
while ([DateTime]::UtcNow -lt $deadline) {
    $proc = Get-Process -Id $ParentPid -ErrorAction SilentlyContinue
    if ($null -eq $proc) {
        break
    }
    Start-Sleep -Milliseconds 150
}

$tempLogDir = Split-Path -Parent $TempLog
if ($tempLogDir -and -not (Test-Path -LiteralPath $tempLogDir)) {
    New-Item -ItemType Directory -Path $tempLogDir -Force | Out-Null
}

$msiArgs = @('/i', ('"' + $StagedMsi + '"'), '/qn', '/norestart', '/l*v', ('"' + $TempLog + '"'))
$msiProc = Start-Process -FilePath $MsiExecExe -ArgumentList $msiArgs -Wait -PassThru -WindowStyle Hidden
$exitCode = if ($null -ne $msiProc) { [int]$msiProc.ExitCode } else { -1 }

try {
    $logsDir = Join-Path $InstallRoot 'logs'
    if (-not (Test-Path -LiteralPath $logsDir)) {
        New-Item -ItemType Directory -Path $logsDir -Force | Out-Null
    }
    $destLog = Join-Path $logsDir (Split-Path -Leaf $TempLog)
    if (Test-Path -LiteralPath $TempLog) {
        Copy-Item -LiteralPath $TempLog -Destination $destLog -Force -ErrorAction SilentlyContinue
    }
    $summaryPath = Join-Path $logsDir 'msi_update_summary.log'
    $stamp = [DateTime]::UtcNow.ToString('o')
    $summaryLine = "$stamp | msiexec_exit=$exitCode | package=$StagedMsi" + [Environment]::NewLine
    [System.IO.File]::AppendAllText($summaryPath, $summaryLine, [System.Text.UTF8Encoding]::new($false))
} catch {
}

if ($exitCode -eq 0) {
    if (Test-Path -LiteralPath $StagedMsi) {
        Remove-Item -LiteralPath $StagedMsi -Force -ErrorAction SilentlyContinue
    }
}

if (Test-Path -LiteralPath $ExePath) {
    Start-Process -FilePath $ExePath -WorkingDirectory $InstallRoot
}