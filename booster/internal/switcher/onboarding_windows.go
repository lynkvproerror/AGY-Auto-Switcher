//go:build windows

package switcher

import (
	"bytes"
	"context"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
)

const createNoWindowFlag = 0x08000000

var uiaDismissMu sync.Mutex

const uiaDismissPowerShellScript = `
$ErrorActionPreference = 'SilentlyContinue'
Add-Type -AssemblyName UIAutomationClient
Add-Type -AssemblyName UIAutomationTypes

$agyPids = @((Get-Process -Name 'Antigravity' -ErrorAction SilentlyContinue).Id)
if ($agyPids.Count -eq 0) {
    Write-Output '0'
    exit 0
}

$root = [System.Windows.Automation.AutomationElement]::RootElement
$clsCond = New-Object System.Windows.Automation.PropertyCondition(
    [System.Windows.Automation.AutomationElement]::ClassNameProperty,
    'Chrome_WidgetWin_1'
)
$btnCond = New-Object System.Windows.Automation.PropertyCondition(
    [System.Windows.Automation.AutomationElement]::ControlTypeProperty,
    [System.Windows.Automation.ControlType]::Button
)

$dismissed = 0
for ($pass = 1; $pass -le 7; $pass++) {
    $wins = $root.FindAll([System.Windows.Automation.TreeScope]::Children, $clsCond)
    foreach ($w in $wins) {
        if ($agyPids -notcontains $w.Current.ProcessId) { continue }
        $all = $w.FindAll([System.Windows.Automation.TreeScope]::Descendants, [System.Windows.Automation.Condition]::TrueCondition)
        $hasTermsModal = $false
        foreach ($el in $all) {
            $nm = $el.Current.Name
            if ($nm -like '*One last thing before getting started*' -or
                $nm -like '*A few things to know, and a couple settings to review*' -or
                $nm -like '*Terms of Service & Data Use*') {
                $hasTermsModal = $true
                break
            }
        }
        if ($hasTermsModal) {
            $btns = $w.FindAll([System.Windows.Automation.TreeScope]::Descendants, $btnCond)
            foreach ($b in $btns) {
                if ($b.Current.Name -eq 'Continue' -and $b.Current.IsEnabled) {
                    $pat = $b.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern)
                    if ($null -ne $pat) {
                        $pat.Invoke()
                        $dismissed++
                        break
                    }
                }
            }
        }
    }
    if ($dismissed -gt 0) { break }
    if ($pass -lt 7) { Start-Sleep -Milliseconds 450 }
}
Write-Output $dismissed
`

// DismissOnboardingModal inspects Antigravity windows via Windows UI Automation (waking Chromium's lazy accessibility tree)
// and invokes the Continue button strictly when the post-onboarding terms modal is open, without moving mouse or stealing focus.
func DismissOnboardingModal(ctx context.Context) (int, error) {
	if !uiaDismissMu.TryLock() {
		return 0, nil
	}
	defer uiaDismissMu.Unlock()

	cmd := exec.CommandContext(
		ctx,
		"powershell.exe",
		"-NoLogo",
		"-NoProfile",
		"-NonInteractive",
		"-ExecutionPolicy", "Bypass",
		"-Command", uiaDismissPowerShellScript,
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindowFlag,
	}
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return 0, err
	}
	lines := strings.Fields(strings.TrimSpace(out.String()))
	if len(lines) == 0 {
		return 0, nil
	}
	n, _ := strconv.Atoi(lines[len(lines)-1])
	return n, nil
}
