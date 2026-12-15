package waybar

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkspaceIncludeMultiFileEditDiffAndBackup(t *testing.T) {
	tmp := t.TempDir()
	stateDir := filepath.Join(tmp, "state")
	t.Setenv("XDG_STATE_HOME", stateDir)

	cfgDir := filepath.Join(tmp, "waybar")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}

	mainCfg := `{
  // Main bar config
  "position": "left",
  "include": ["./modules.json"],
  "modules-left": ["clock"],
  "modules-right": ["custom/battery"]
}
`
	incCfg := `{
  // Module definitions
  "clock": {
    "interval": 15,
    "format": "{:%H:%M}"
  },
  "custom/battery": {
    "exec": "echo 99%",
    "interval": 10
  }
}
`
	colorsCSS := `@define-color surface #081414;
@define-color primary #911C22;
`
	styleCSS := `@import "./colors.css";
window#waybar {
  background: alpha(@surface, 0.90);
}
`
	mustWrite := func(name, content string) {
		if err := os.WriteFile(filepath.Join(cfgDir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite("config.jsonc", mainCfg)
	mustWrite("modules.json", incCfg)
	mustWrite("colors.css", colorsCSS)
	mustWrite("style.css", styleCSS)

	ws, err := LoadWorkspace(cfgDir)
	if err != nil {
		t.Fatalf("LoadWorkspace failed: %v", err)
	}
	if len(ws.Includes) != 1 || len(ws.ImportedCSS) != 1 {
		t.Fatalf("expected 1 include and 1 imported css, got %d / %d", len(ws.Includes), len(ws.ImportedCSS))
	}

	// Edit a module defined in modules.json and ensure modules.json (not config.jsonc) is modified.
	if err := ws.SetModuleProp(0, "clock", "interval", 60); err != nil {
		t.Fatalf("SetModuleProp failed: %v", err)
	}
	if ws.MainConfig.Doc.Source != ws.MainConfig.OriginalSource {
		t.Fatalf("expected config.jsonc to stay untouched")
	}
	if !strings.Contains(ws.Includes[0].Doc.Source, "// Module definitions") {
		t.Fatalf("lost comment in modules.json")
	}

	diffs := ws.ComputeDiffs()
	if len(diffs) != 1 || diffs[0].RelName != "modules.json" {
		t.Fatalf("unexpected diffs: %+v", diffs)
	}

	// Backup and restore round-trip.
	be, err := CreateBackup(ws, "test")
	if err != nil {
		t.Fatalf("CreateBackup failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(cfgDir, "modules.json"), []byte(`{"broken": true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RestoreBackup(be); err != nil {
		t.Fatalf("RestoreBackup failed: %v", err)
	}
	restored, _ := os.ReadFile(filepath.Join(cfgDir, "modules.json"))
	if string(restored) != incCfg {
		t.Fatalf("restored file mismatch:\n%s", string(restored))
	}
}
