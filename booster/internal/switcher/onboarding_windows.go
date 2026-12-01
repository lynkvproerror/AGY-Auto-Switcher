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
	"time"
)

const createNoWindowFlag = 0x08000000

var uiaDismissMu sync.Mutex

const uiaSharedFunctions = `
$ErrorActionPreference = 'SilentlyContinue'
Add-Type -AssemblyName UIAutomationClient
Add-Type -AssemblyName UIAutomationTypes

$root = [System.Windows.Automation.AutomationElement]::RootElement
$walker = [System.Windows.Automation.TreeWalker]::ControlViewWalker
$clsCond = New-Object System.Windows.Automation.PropertyCondition(
    [System.Windows.Automation.AutomationElement]::ClassNameProperty,
    'Chrome_WidgetWin_1'
)
$btnCond = New-Object System.Windows.Automation.AndCondition(
    (New-Object System.Windows.Automation.PropertyCondition(
        [System.Windows.Automation.AutomationElement]::ControlTypeProperty,
        [System.Windows.Automation.ControlType]::Button
    )),
    (New-Object System.Windows.Automation.PropertyCondition(
        [System.Windows.Automation.AutomationElement]::NameProperty,
        'Continue'
    ))
)

function Test-IsTermsModalContainer($container) {
    if ($null -eq $container) { return $false }
    $desc = $container.FindAll([System.Windows.Automation.TreeScope]::Descendants, [System.Windows.Automation.Condition]::TrueCondition)
    if ($desc.Count -lt 5 -or $desc.Count -gt 130) { return $false }
    $hasHeading = $false
    $hasMarker = $false
    foreach ($el in $desc) {
        $ct = $el.Current.ControlType.ProgrammaticName
        $nm = $el.Current.Name
        if ([string]::IsNullOrEmpty($nm)) { continue }
        # Note: .NET UIAutomationClient maps HTML <h2> headings to ControlType.Text (LocalizedControlType = 'heading')!
        if (($ct -eq 'ControlType.Text' -or $ct -eq 'ControlType.Heading') -and
            ($nm.StartsWith('One last thing before getting started') -or $nm -eq 'Terms of Service & Data Use')) {
            $hasHeading = $true
        }
        if ($ct -eq 'ControlType.Text' -and
            ($nm -eq 'A few things to know, and a couple settings to review.' -or
             $nm -eq 'Optimized for you' -or
             $nm -eq 'Built to help, not hurt' -or
             $nm -eq 'Terms and Privacy:')) {
            $hasMarker = $true
        }
        if ($hasHeading -and $hasMarker) { return $true }
    }
    return $false
}

function Invoke-OnceOnboardingDismiss() {
    $agyPids = @((Get-Process -Name 'Antigravity' -ErrorAction SilentlyContinue).Id)
    if ($agyPids.Count -eq 0) { return 0 }
    $count = 0
    $wins = $root.FindAll([System.Windows.Automation.TreeScope]::Children, $clsCond)
    foreach ($w in $wins) {
        if ($agyPids -notcontains $w.Current.ProcessId) { continue }
        $btns = $w.FindAll([System.Windows.Automation.TreeScope]::Descendants, $btnCond)
        foreach ($b in $btns) {
            if (-not $b.Current.IsEnabled) { continue }
            $cur = $b
            $matchedModal = $false
            for ($up = 1; $up -le 7; $up++) {
                $cur = $walker.GetParent($cur)
                if ($null -eq $cur -or $cur -eq $w -or $cur -eq $root) { break }
                if (Test-IsTermsModalContainer $cur) {
                    $matchedModal = $true
                    break
                }
            }
            if ($matchedModal) {
                $pat = $b.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern)
                if ($null -ne $pat) {
                    $pat.Invoke()
                    $count++
                    break
                }
            }
        }
    }
    return $count
}
`

const uiaDismissBurstScript = uiaSharedFunctions + `
$dismissed = 0
for ($pass = 1; $pass -le 20; $pass++) {
    $c = Invoke-OnceOnboardingDismiss
    if ($c -gt 0) {
        $dismissed += $c
        break
    }
    if ($pass -lt 20) { Start-Sleep -Milliseconds 450 }
}
Write-Output $dismissed
`

const uiaPersistentWatchScript = uiaSharedFunctions + `
while ($true) {
    $null = Invoke-OnceOnboardingDismiss
    Start-Sleep -Milliseconds 950
}
`

// DismissOnboardingModal runs a multi-pass UIA scan after an account switch and clicks Continue strictly inside the onboarding terms modal.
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
		"-Command", uiaDismissBurstScript,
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

// RunOnboardingPopupWatcher maintains a single lightweight persistent hidden UIA watcher process so even delayed
// onboarding modals (triggered minutes after a RAM hot-swap when Antigravity refreshes userStatus) are dismissed within <1s.
func RunOnboardingPopupWatcher(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}
		cmd := exec.CommandContext(
			ctx,
			"powershell.exe",
			"-NoLogo",
			"-NoProfile",
			"-NonInteractive",
			"-ExecutionPolicy", "Bypass",
			"-Command", uiaPersistentWatchScript,
		)
		cmd.SysProcAttr = &syscall.SysProcAttr{
			HideWindow:    true,
			CreationFlags: createNoWindowFlag,
		}
		_ = cmd.Run()
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
	}
}
