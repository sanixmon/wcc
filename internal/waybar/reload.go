package waybar

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/sanixmon/wcc/internal/css"
	"github.com/sanixmon/wcc/internal/jsonc"
)

// ApplyResult summarizes what happened when saving and reloading Waybar.
type ApplyResult struct {
	Backup       *BackupEntry
	FilesWritten []string
	ReloadMethod string // "SIGUSR2", "restart", or "saved-only"
	WaybarAlive  bool
	ErrorLog     string
}

var geometryKeys = map[string]bool{
	"position":    true,
	"layer":       true,
	"width":       true,
	"height":      true,
	"margin":      true,
	"margin-top":  true,
	"margin-bottom": true,
	"margin-left": true,
	"margin-right": true,
	"exclusive":   true,
	"passthrough": true,
	"output":      true,
}

// ValidateWorkspace ensures all JSONC and CSS files in ws currently parse cleanly.
func ValidateWorkspace(ws *Workspace) error {
	for _, cf := range ws.AllJSONC {
		if _, err := jsonc.Parse(cf.Doc.Source); err != nil {
			return fmt.Errorf("%s: %w", cf.RelName, err)
		}
	}
	for _, cf := range ws.AllCSS {
		if _, err := css.Parse(cf.Sheet.Source); err != nil {
			return fmt.Errorf("%s: %w", cf.RelName, err)
		}
	}
	return nil
}

// ApplyAndReload validates, creates a backup, writes modified files atomically, and reloads Waybar.
func ApplyAndReload(ws *Workspace) (ApplyResult, error) {
	var res ApplyResult
	if err := ValidateWorkspace(ws); err != nil {
		return res, err
	}

	backup, err := CreateBackup(ws, "apply")
	if err != nil {
		return res, fmt.Errorf("create backup: %w", err)
	}
	res.Backup = backup

	needsRestart := detectNeedsRestart(ws)

	for _, cf := range ws.AllJSONC {
		if cf.Doc.Source != cf.OriginalSource {
			if err := writeAtomic(cf.Path, []byte(cf.Doc.Source)); err != nil {
				return res, fmt.Errorf("write %s: %w", cf.RelName, err)
			}
			res.FilesWritten = append(res.FilesWritten, cf.RelName)
		}
	}
	for _, cf := range ws.AllCSS {
		if cf.Sheet.Source != cf.OriginalSource {
			if err := writeAtomic(cf.Path, []byte(cf.Sheet.Source)); err != nil {
				return res, fmt.Errorf("write %s: %w", cf.RelName, err)
			}
			res.FilesWritten = append(res.FilesWritten, cf.RelName)
		}
	}

	ws.MarkSaved()

	method, alive, errLog := ReloadWaybar(ws, needsRestart)
	res.ReloadMethod = method
	res.WaybarAlive = alive
	res.ErrorLog = errLog
	return res, nil
}

// ReloadWaybar reloads a running Waybar via SIGUSR2 or performs a detached restart when geometry changed.
func ReloadWaybar(ws *Workspace, forceRestart bool) (method string, alive bool, errLog string) {
	pids := findWaybarPIDs()
	if len(pids) == 0 {
		if _, err := exec.LookPath("waybar"); err != nil {
			return "saved-only", false, "waybar binary not found in PATH"
		}
		return startWaybar(ws)
	}

	if !forceRestart {
		sent := false
		for _, pid := range pids {
			if err := syscall.Kill(pid, syscall.SIGUSR2); err == nil {
				sent = true
			}
		}
		if sent {
			time.Sleep(300 * time.Millisecond)
			if len(findWaybarPIDs()) > 0 {
				return "SIGUSR2", true, ""
			}
			// If Waybar crashed after SIGUSR2, capture diagnostics by restarting.
			return startWaybar(ws)
		}
	}

	for _, pid := range pids {
		_ = syscall.Kill(pid, syscall.SIGTERM)
	}
	deadline := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if len(findWaybarPIDs()) == 0 {
			break
		}
		time.Sleep(75 * time.Millisecond)
	}
	return startWaybar(ws)
}

func startWaybar(ws *Workspace) (string, bool, string) {
	args := []string{}
	if ws != nil && ws.MainConfig != nil {
		args = append(args, "-c", ws.MainConfig.Path)
	}
	if ws != nil && ws.MainCSS != nil {
		args = append(args, "-s", ws.MainCSS.Path)
	}

	logFile, err := os.CreateTemp("", "wcc-waybar-*.log")
	var logPath string
	if err == nil {
		logPath = logFile.Name()
		defer func() { _ = logFile.Close() }()
	}

	cmd := exec.Command("waybar", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if logFile != nil {
		cmd.Stdout = logFile
		cmd.Stderr = logFile
	}
	if err := cmd.Start(); err != nil {
		return "restart", false, err.Error()
	}

	// Wait briefly to see if Waybar exits immediately due to invalid config/CSS.
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case waitErr := <-done:
		var logText string
		if logPath != "" {
			if b, rerr := os.ReadFile(logPath); rerr == nil {
				logText = strings.TrimSpace(string(b))
			}
			_ = os.Remove(logPath)
		}
		if logText == "" && waitErr != nil {
			logText = waitErr.Error()
		}
		return "restart", false, logText
	case <-time.After(500 * time.Millisecond):
		if logPath != "" {
			_ = os.Remove(logPath)
		}
		return "restart", true, ""
	}
}

func findWaybarPIDs() []int {
	out, err := exec.Command("pgrep", "-x", "waybar").Output()
	if err != nil {
		return nil
	}
	var pids []int
	for _, field := range strings.Fields(string(out)) {
		if pid, err := strconv.Atoi(field); err == nil && pid > 0 {
			pids = append(pids, pid)
		}
	}
	return pids
}

func detectNeedsRestart(ws *Workspace) bool {
	if ws.MainConfig == nil || ws.MainConfig.Doc.Source == ws.MainConfig.OriginalSource {
		return false
	}
	origDoc, err := jsonc.Parse(ws.MainConfig.OriginalSource)
	if err != nil {
		return true
	}
	origBars := 1
	if origDoc.Root.Kind == jsonc.KindArray {
		origBars = len(origDoc.Root.Elements)
	}
	if origBars != ws.BarCount() {
		return true
	}
	for i := 0; i < ws.BarCount(); i++ {
		var ob *jsonc.Node
		if origDoc.Root.Kind == jsonc.KindArray {
			ob = origDoc.Root.Index(i)
		} else {
			ob = origDoc.Root
		}
		nb := ws.BarNode(i)
		for k := range geometryKeys {
			ov := ob.Get(k)
			nv := nb.Get(k)
			if (ov == nil) != (nv == nil) {
				return true
			}
			if ov != nil && nv != nil && ov.Raw != nv.Raw {
				return true
			}
		}
	}
	return false
}
