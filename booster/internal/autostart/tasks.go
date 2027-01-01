package autostart

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	// DefaultLogonTaskName is the Windows Task Scheduler task starting the daemon at user sign-in.
	DefaultLogonTaskName = `\AGY-Auto-Switcher-Logon`
	// DefaultWatchdogTaskName is the Windows Task Scheduler 1-minute keepalive task resurrecting daemon + watchdog if both are killed.
	DefaultWatchdogTaskName = `\AGY-Auto-Switcher-Watchdog`
)

func escapeXMLText(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&apos;",
	)
	return r.Replace(s)
}

func quoteWinCmdArg(a string) string {
	if a == "" {
		return `""`
	}
	if !strings.ContainsAny(a, " \t\"") {
		return a
	}
	var b strings.Builder
	b.WriteByte('"')
	slashes := 0
	for i := 0; i < len(a); i++ {
		ch := a[i]
		if ch == '\\' {
			slashes++
			continue
		}
		if ch == '"' {
			for k := 0; k < slashes*2+1; k++ {
				b.WriteByte('\\')
			}
			b.WriteByte('"')
			slashes = 0
			continue
		}
		for k := 0; k < slashes; k++ {
			b.WriteByte('\\')
		}
		slashes = 0
		b.WriteByte(ch)
	}
	for k := 0; k < slashes*2; k++ {
		b.WriteByte('\\')
	}
	b.WriteByte('"')
	return b.String()
}

func joinWinCmdArgs(args []string) string {
	parts := make([]string, 0, len(args))
	for _, a := range args {
		parts = append(parts, quoteWinCmdArg(a))
	}
	return strings.Join(parts, " ")
}

// BuildLogonTaskXML renders a UTF-16 Windows Task Scheduler v1.2 XML definition that starts AGY Auto Switcher
// windowlessly at interactive user logon with unlimited uptime and zero battery throttling.
func BuildLogonTaskXML(exePath, workDir string, args []string, highestAvailable bool) string {
	runLevel := "LeastPrivilege"
	if highestAvailable {
		runLevel = "HighestAvailable"
	}
	fullArgs := append([]string(nil), args...)
	if strings.TrimSpace(workDir) != "" && !containsFlagArg(fullArgs, "--repo") {
		fullArgs = append(fullArgs, "--repo", workDir)
	}
	argLine := joinWinCmdArgs(fullArgs)
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <Description>AGY Auto Switcher - Windowless Logon Autostart</Description>
  </RegistrationInfo>
  <Triggers>
    <LogonTrigger>
      <Enabled>true</Enabled>
    </LogonTrigger>
  </Triggers>
  <Principals>
    <Principal id="Author">
      <LogonType>InteractiveToken</LogonType>
      <RunLevel>%s</RunLevel>
    </Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <AllowHardTerminate>true</AllowHardTerminate>
    <StartWhenAvailable>true</StartWhenAvailable>
    <RunOnlyIfNetworkAvailable>false</RunOnlyIfNetworkAvailable>
    <IdleSettings>
      <StopOnIdleEnd>false</StopOnIdleEnd>
      <RestartOnIdle>false</RestartOnIdle>
    </IdleSettings>
    <AllowStartOnDemand>true</AllowStartOnDemand>
    <Enabled>true</Enabled>
    <Hidden>true</Hidden>
    <RunOnlyIfIdle>false</RunOnlyIfIdle>
    <WakeToRun>false</WakeToRun>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <Priority>5</Priority>
  </Settings>
  <Actions Context="Author">
    <Exec>
      <Command>%s</Command>
      <Arguments>%s</Arguments>
      <WorkingDirectory>%s</WorkingDirectory>
    </Exec>
  </Actions>
</Task>
`, runLevel, escapeXMLText(exePath), escapeXMLText(argLine), escapeXMLText(workDir))
}

// BuildWatchdogTaskXML renders a UTF-16 Windows Task Scheduler v1.2 XML definition that runs a <5ms windowless
// `--watchdog-ensure` check every 1 minute while the PC is on, recovering from simultaneous daemon+watchdog termination.
func BuildWatchdogTaskXML(exePath, workDir string, port int, highestAvailable bool) string {
	runLevel := "LeastPrivilege"
	if highestAvailable {
		runLevel = "HighestAvailable"
	}
	if port <= 0 {
		port = 18990
	}
	wdArgs := []string{"--watchdog-ensure", "--port", strconv.Itoa(port)}
	if strings.TrimSpace(workDir) != "" {
		wdArgs = append(wdArgs, "--repo", workDir)
	}
	argLine := joinWinCmdArgs(wdArgs)
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <Description>AGY Auto Switcher - 1-Minute Crash Recovery KeepAlive</Description>
  </RegistrationInfo>
  <Triggers>
    <LogonTrigger>
      <Enabled>true</Enabled>
      <Repetition>
        <Interval>PT1M</Interval>
        <StopAtDurationEnd>false</StopAtDurationEnd>
      </Repetition>
    </LogonTrigger>
    <TimeTrigger>
      <StartBoundary>2026-01-01T00:00:00</StartBoundary>
      <Enabled>true</Enabled>
      <Repetition>
        <Interval>PT1M</Interval>
        <StopAtDurationEnd>false</StopAtDurationEnd>
      </Repetition>
    </TimeTrigger>
  </Triggers>
  <Principals>
    <Principal id="Author">
      <LogonType>InteractiveToken</LogonType>
      <RunLevel>%s</RunLevel>
    </Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <AllowHardTerminate>true</AllowHardTerminate>
    <StartWhenAvailable>true</StartWhenAvailable>
    <RunOnlyIfNetworkAvailable>false</RunOnlyIfNetworkAvailable>
    <IdleSettings>
      <StopOnIdleEnd>false</StopOnIdleEnd>
      <RestartOnIdle>false</RestartOnIdle>
    </IdleSettings>
    <AllowStartOnDemand>true</AllowStartOnDemand>
    <Enabled>true</Enabled>
    <Hidden>true</Hidden>
    <RunOnlyIfIdle>false</RunOnlyIfIdle>
    <WakeToRun>false</WakeToRun>
    <ExecutionTimeLimit>PT1M</ExecutionTimeLimit>
    <Priority>6</Priority>
  </Settings>
  <Actions Context="Author">
    <Exec>
      <Command>%s</Command>
      <Arguments>%s</Arguments>
      <WorkingDirectory>%s</WorkingDirectory>
    </Exec>
  </Actions>
</Task>
`, runLevel, escapeXMLText(exePath), escapeXMLText(argLine), escapeXMLText(workDir))
}

func containsFlagArg(args []string, flagName string) bool {
	for _, a := range args {
		if a == flagName || strings.HasPrefix(a, flagName+"=") {
			return true
		}
	}
	return false
}

func expectedTaskStamp(snap taskSnapshot) string {
	h := sha256.New()
	_, _ = h.Write([]byte(BuildLogonTaskXML(snap.exePath, snap.workDir, snap.args, true)))
	_, _ = h.Write([]byte(BuildWatchdogTaskXML(snap.exePath, snap.workDir, snap.port, true)))
	return hex.EncodeToString(h.Sum(nil))
}

func scheduledTasksHealthyWithSnapshot(snap taskSnapshot) bool {
	if !snap.syncTasks || snap.taskRunner == nil {
		return true
	}
	wantStamp := expectedTaskStamp(snap)
	if snap.taskStampPath != "" {
		raw, err := os.ReadFile(snap.taskStampPath)
		if err != nil || strings.TrimSpace(string(raw)) != wantStamp {
			return false
		}
	} else {
		return false
	}
	if err := snap.taskRunner([]string{"/Query", "/TN", DefaultLogonTaskName}); err != nil {
		return false
	}
	if err := snap.taskRunner([]string{"/Query", "/TN", DefaultWatchdogTaskName}); err != nil {
		return false
	}
	return true
}

func registerOneTaskWithSnapshot(snap taskSnapshot, taskName string, buildXML func(highest bool) string) error {
	writeAndCreate := func(highest bool) error {
		xmlBytes := EncodeUTF16LEWithBOM(buildXML(highest))
		f, err := os.CreateTemp("", "agy-task-*.xml")
		if err != nil {
			return err
		}
		tmpPath := f.Name()
		_, wErr := f.Write(xmlBytes)
		cErr := f.Close()
		defer os.Remove(tmpPath)
		if wErr != nil {
			return wErr
		}
		if cErr != nil {
			return cErr
		}
		return snap.taskRunner([]string{"/Create", "/TN", taskName, "/XML", tmpPath, "/F"})
	}
	if err := writeAndCreate(true); err == nil {
		return nil
	}
	return writeAndCreate(false)
}

func registerScheduledTasksWithSnapshot(snap taskSnapshot) error {
	if !snap.syncTasks || snap.taskRunner == nil {
		return nil
	}
	if err := registerOneTaskWithSnapshot(snap, DefaultLogonTaskName, func(highest bool) string {
		return BuildLogonTaskXML(snap.exePath, snap.workDir, snap.args, highest)
	}); err != nil {
		return err
	}
	if err := registerOneTaskWithSnapshot(snap, DefaultWatchdogTaskName, func(highest bool) string {
		return BuildWatchdogTaskXML(snap.exePath, snap.workDir, snap.port, highest)
	}); err != nil {
		return err
	}
	if snap.taskStampPath != "" {
		_ = os.MkdirAll(filepath.Dir(snap.taskStampPath), 0o755)
		_ = os.WriteFile(snap.taskStampPath, []byte(expectedTaskStamp(snap)+"\r\n"), 0o644)
	}
	return nil
}

func removeScheduledTasksWithSnapshot(snap taskSnapshot) {
	if !snap.syncTasks || snap.taskRunner == nil {
		return
	}
	_ = snap.taskRunner([]string{"/Delete", "/TN", DefaultLogonTaskName, "/F"})
	_ = snap.taskRunner([]string{"/Delete", "/TN", DefaultWatchdogTaskName, "/F"})
	if snap.taskStampPath != "" {
		_ = os.Remove(snap.taskStampPath)
	}
}
