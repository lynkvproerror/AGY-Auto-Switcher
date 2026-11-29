<#
.SYNOPSIS
    Trình khởi chạy cô lập an toàn (Host-Safe Sandbox Launcher) cho AS Auto Switcher v1.5.10.
.DESCRIPTION
    Mặc định (Mode = Launch) tự động tạo bản thực thi sandbox (`AS_Auto_Switcher_SafeSandbox.exe`) đã vô hiệu hóa
    6 hàm gọi trực tiếp tiến trình hệ thống & Windows Credential Manager, kết hợp cô lập 13 biến môi trường vào
    `sandbox_runtime\`, giúp mở và bấm thử toàn bộ giao diện GUI an toàn tuyệt đối mà không ngắt phiên Antigravity đang chạy.
#>
[CmdletBinding()]
param(
    [ValidateSet("Interactive", "Launch", "LaunchUnmodifiedWithChromeScan", "DryCheck", "CleanSandbox")]
    [string]$Mode = "Interactive",

    [switch]$Force
)

$ErrorActionPreference = "Stop"
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8

$RepoRoot    = Split-Path -Parent $PSScriptRoot
$ExePath     = Join-Path $RepoRoot "release_pkg\bin\AS_Auto_Switcher.exe"
$SandboxRoot = Join-Path $RepoRoot "sandbox_runtime"
$SafeExePath = Join-Path $SandboxRoot "bin\AS_Auto_Switcher_SafeSandbox.exe"
$ExpectedSha = "7496C59987C2740634A3C60391793FC3D382FE7293C22AFEBFA97D9849AEF58C"

function Write-Header([string]$Title) {
    Write-Host ""
    Write-Host "======================================================================" -ForegroundColor Cyan
    Write-Host "  $Title" -ForegroundColor Cyan
    Write-Host "======================================================================" -ForegroundColor Cyan
}

function Get-Sha256Hex([string]$FilePath) {
    $sha256 = [System.Security.Cryptography.SHA256]::Create()
    $stream = [System.IO.File]::OpenRead($FilePath)
    try {
        return ([System.BitConverter]::ToString($sha256.ComputeHash($stream))).Replace("-", "").ToUpperInvariant()
    } finally {
        $stream.Dispose()
        $sha256.Dispose()
    }
}

function Build-HostSafeSandboxBinary {
    if (Test-Path -LiteralPath $SafeExePath) {
        return $SafeExePath
    }
    $binDir = Split-Path -Parent $SafeExePath
    New-Item -ItemType Directory -Force -Path $binDir | Out-Null

    # Dùng Python + pefile tạo bản copy SafeSandbox vô hiệu hóa 6 hàm proc/secretstore chạm OS thật
    $pyCode = @"
import pefile, pathlib
src = pathlib.Path(r'$ExePath')
dst = pathlib.Path(r'$SafeExePath')
raw = bytearray(src.read_bytes())
pe = pefile.PE(data=bytes(raw), fast_load=True)
base = pe.OPTIONAL_HEADER.ImageBase
stub = bytes.fromhex('31c031db31c931ff31f6c3')
for va in (0x140397B80, 0x140398620, 0x140398E20, 0x1405F8D60, 0x1405F8E20, 0x1405F92A0):
    off = pe.get_offset_from_rva(va - base)
    raw[off:off+len(stub)] = stub
dst.write_bytes(raw)
"@
    & "C:\Python313\python.exe" -c $pyCode
    if ($LASTEXITCODE -ne 0 -or -not (Test-Path -LiteralPath $SafeExePath)) {
        throw "Không thể khởi tạo nhị phân SafeSandbox tại: $SafeExePath"
    }
    return $SafeExePath
}

function Invoke-CleanSandbox {
    Write-Header "DỌN DẸP MÔI TRƯỜNG THỬ NGHIỆM (SANDBOX)"
    $running = @(Get-Process -Name "AS_Auto_Switcher", "AS_Auto_Switcher_SafeSandbox" -ErrorAction SilentlyContinue)
    if ($running.Count -gt 0) {
        Write-Host "[!] Đang đóng cửa sổ AS Auto Switcher (PID: $($running.Id -join ', '))..." -ForegroundColor Yellow
        $running | Stop-Process -Force
        Start-Sleep -Milliseconds 600
    }
    if (-not (Test-Path -LiteralPath $SandboxRoot)) {
        Write-Host "[OK] Thư mục sandbox_runtime chưa tồn tại hoặc đã sạch: $SandboxRoot" -ForegroundColor Green
        return
    }
    Remove-Item -LiteralPath $SandboxRoot -Recurse -Force
    Write-Host "[OK] Đã xóa sạch toàn bộ dữ liệu thử nghiệm tại: $SandboxRoot" -ForegroundColor Green
}

function Initialize-SandboxLayout([bool]$IsolateLocalAppData) {
    $dirs = @{
        DataDir             = Join-Path $SandboxRoot "as_data"
        AntigravityStoreDir = Join-Path $SandboxRoot "antigravity_store"
        CodexStoreDir       = Join-Path $SandboxRoot "codex_store"
        CodexHome           = Join-Path $SandboxRoot "codex_home"
        AgAppStorage        = Join-Path $SandboxRoot "ag_app_storage\User\globalStorage"
        AgCliData           = Join-Path $SandboxRoot "ag_cli_data"
        AppDataRoaming      = Join-Path $SandboxRoot "appdata_roaming"
        LocalAppData        = Join-Path $SandboxRoot "localappdata"
        FakeBin             = Join-Path $SandboxRoot "fake_bins"
    }
    foreach ($d in $dirs.Values) {
        New-Item -ItemType Directory -Force -Path $d | Out-Null
    }

    $envMap = [ordered]@{
        AS_DATA_DIR                       = $dirs.DataDir
        ANTIGRAVITY_STORE_DIR             = $dirs.AntigravityStoreDir
        CODEX_STORE_DIR                   = $dirs.CodexStoreDir
        CODEX_HOME                        = $dirs.CodexHome
        ANTIGRAVITY_APP_STORAGE_PATH      = $dirs.AgAppStorage
        ANTIGRAVITY_CLI_DATA_DIR          = $dirs.AgCliData
        ANTIGRAVITY_CLI_TOKEN_FILE        = Join-Path $dirs.AgCliData "cli_oauth_token.json"
        ANTIGRAVITY_STANDALONE_TOKEN_FILE = Join-Path $dirs.AgCliData "standalone_oauth_token.json"
        ANTIGRAVITY_APP_PATH              = Join-Path $dirs.FakeBin "Antigravity_Disabled_In_Sandbox.exe"
        ANTIGRAVITY_CLI_BIN               = Join-Path $dirs.FakeBin "agy_disabled_in_sandbox.exe"
        CODEX_CLI_PATH                    = Join-Path $dirs.FakeBin "codex_disabled_in_sandbox.exe"
        ANTIGRAVITY_CLOUD_CODE_VERSION    = "2.26.0"
        APPDATA                           = $dirs.AppDataRoaming
    }

    if ($IsolateLocalAppData) {
        $envMap["LOCALAPPDATA"] = $dirs.LocalAppData
    }

    return $envMap
}

function Show-Diagnostics([System.Collections.IDictionary]$EnvMap, [bool]$IsolateLocalAppData, [bool]$UseHostSafeMock) {
    if (-not (Test-Path -LiteralPath $ExePath)) {
        throw "Không tìm thấy file thực thi tại: $ExePath"
    }

    $fileInfo = Get-Item -LiteralPath $ExePath
    $hash     = Get-Sha256Hex -FilePath $ExePath
    if ($hash -ne $ExpectedSha) {
        throw "CẢNH BÁO: SHA-256 của AS_Auto_Switcher.exe ($hash) không khớp bản gốc ($ExpectedSha)!"
    }
    $verOut   = (& $ExePath --version 2>&1 | Out-String).Trim()

    Write-Header "KIỂM TRA NHỊ PHÂN & CẤU HÌNH CÔ LẬP"
    Write-Host ("  Binary gốc   : {0} ({1:N0} bytes)" -f $ExePath, $fileInfo.Length)
    Write-Host ("  Version CLI  : {0}" -f $verOut) -ForegroundColor Green
    Write-Host ("  SHA-256      : {0} (Khớp 100%)" -f $hash) -ForegroundColor Green
    Write-Host ("  Chế độ chạy  : {0}" -f ($(if ($UseHostSafeMock) { "SAFE SANDBOX (Đã ngắt hoàn toàn kết nối tới language_server & Credential Manager)" } else { "BẢN GỐC (Cảnh báo: Chạm tiến trình & Credential Manager thật)" }))) -ForegroundColor Cyan
    Write-Host ("  Chặn quét Chrome thật : {0}" -f ($(if ($IsolateLocalAppData) { "BẬT (LOCALAPPDATA trỏ vào sandbox)" } else { "TẮT" })))
    Write-Host ""
    Write-Host "  Các biến môi trường cô lập áp dụng cho tiến trình con:" -ForegroundColor White
    foreach ($k in $EnvMap.Keys) {
        Write-Host ("    {0,-35} = {1}" -f $k, $EnvMap[$k]) -ForegroundColor Gray
    }
}

function Start-IsolatedGui([bool]$IsolateLocalAppData, [bool]$UseHostSafeMock) {
    $envMap = Initialize-SandboxLayout -IsolateLocalAppData $IsolateLocalAppData
    Show-Diagnostics -EnvMap $envMap -IsolateLocalAppData $IsolateLocalAppData -UseHostSafeMock $UseHostSafeMock

    $targetExe = $ExePath
    if ($UseHostSafeMock) {
        $targetExe = Build-HostSafeSandboxBinary
    }

    if (-not $Force) {
        Write-Host ""
        $confirm = Read-Host "Nhập 'Y' để mở giao diện AS Auto Switcher (hoặc phím khác để hủy)"
        if ($confirm -notmatch '^[Yy]$') {
            Write-Host "Đã hủy khởi chạy theo yêu cầu." -ForegroundColor Yellow
            return
        }
    }

    $psi = [System.Diagnostics.ProcessStartInfo]::new()
    $psi.FileName = $targetExe
    $psi.WorkingDirectory = $SandboxRoot
    $psi.UseShellExecute = $false
    foreach ($k in $envMap.Keys) {
        $psi.Environment[$k] = [string]$envMap[$k]
    }

    $proc = [System.Diagnostics.Process]::Start($psi)
    Write-Host ""
    Write-Host ("[OK] Đã khởi chạy GUI thành công (PID: {0})!" -f $proc.Id) -ForegroundColor Green
    Write-Host ("     Thực thi : {0}" -f $targetExe) -ForegroundColor Cyan
    Write-Host ("     Dữ liệu  : {0}" -f $SandboxRoot) -ForegroundColor Cyan
}

if ($Mode -eq "Interactive") {
    Write-Header "MENU KIỂM THỬ CÔ LẬP - AS AUTO SWITCHER v1.5.10"
    Write-Host "  [1] Mở GUI Safe Sandbox (Ngắt chạm Antigravity/WinCred thật + Chặn quét Chrome) [Khuyên dùng]" -ForegroundColor Green
    Write-Host "  [2] Mở GUI Bản gốc kèm cô lập thư mục dữ liệu (Cho phép quét Chrome thật)"
    Write-Host "  [3] Kiểm tra nhanh cấu hình & nhị phân (DryCheck - Không mở GUI)"
    Write-Host "  [4] Đóng GUI & Dọn sạch toàn bộ dữ liệu thử nghiệm (Xóa sandbox_runtime\)"
    Write-Host "  [0] Thoát"
    Write-Host ""
    $choice = Read-Host "Chọn chức năng (0-4)"
    switch ($choice) {
        "1" { $Mode = "Launch" }
        "2" { $Mode = "LaunchUnmodifiedWithChromeScan" }
        "3" { $Mode = "DryCheck" }
        "4" { $Mode = "CleanSandbox" }
        default { Write-Host "Đã thoát."; exit 0 }
    }
}

switch ($Mode) {
    "DryCheck" {
        $envMap = Initialize-SandboxLayout -IsolateLocalAppData $true
        Show-Diagnostics -EnvMap $envMap -IsolateLocalAppData $true -UseHostSafeMock $true
        Write-Host ""
        Write-Host "[PASS] DryCheck hoàn tất thành công (chưa mở GUI)." -ForegroundColor Green
    }
    "Launch" {
        Start-IsolatedGui -IsolateLocalAppData $true -UseHostSafeMock $true
    }
    "LaunchUnmodifiedWithChromeScan" {
        Start-IsolatedGui -IsolateLocalAppData $false -UseHostSafeMock $false
    }
    "CleanSandbox" {
        Invoke-CleanSandbox
    }
}
