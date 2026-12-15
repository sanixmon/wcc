package jsonc

import (
	"strings"
	"testing"
)

func TestParseAndCommentPreservingEdit(t *testing.T) {
	src := `{
  // Bar header comment
  "position": "left",
  "width": 48, /* inline block comment */
  "modules-left": ["custom/launcher", "niri/workspaces", ],
  "clock": {
    // Keep this clock comment
    "interval": 15,
    "format": "{:%H\n%M}"
  }
}
`
	doc, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if pos, ok := doc.Root.Get("position").AsString(); !ok || pos != "left" {
		t.Fatalf("expected position=left, got %q (%v)", pos, ok)
	}

	// Update existing nested value and verify comments remain intact.
	if err := doc.SetAtPath([]PathSeg{KeySeg("clock")}, "interval", "30"); err != nil {
		t.Fatalf("SetAtPath update failed: %v", err)
	}
	if !strings.Contains(doc.Source, "// Bar header comment") {
		t.Fatalf("lost top comment after edit:\n%s", doc.Source)
	}
	if !strings.Contains(doc.Source, "// Keep this clock comment") {
		t.Fatalf("lost nested comment after edit:\n%s", doc.Source)
	}
	if iv, ok := doc.Resolve(KeySeg("clock"), KeySeg("interval")).AsInt(); !ok || iv != 30 {
		t.Fatalf("expected interval=30, got %d", iv)
	}

	// Insert new key into clock object.
	if err := doc.SetAtPath([]PathSeg{KeySeg("clock")}, "timezone", `"Asia/Jakarta"`); err != nil {
		t.Fatalf("SetAtPath insert failed: %v", err)
	}
	if tz, ok := doc.Resolve(KeySeg("clock"), KeySeg("timezone")).AsString(); !ok || tz != "Asia/Jakarta" {
		t.Fatalf("expected timezone=Asia/Jakarta, got %q", tz)
	}

	// Delete key and verify valid JSONC remains.
	if err := doc.DeleteAtPath([]PathSeg{KeySeg("clock")}, "interval"); err != nil {
		t.Fatalf("DeleteAtPath failed: %v", err)
	}
	if doc.Resolve(KeySeg("clock"), KeySeg("interval")) != nil {
		t.Fatalf("expected interval to be deleted")
	}
}

func TestMultiBarArrayEdit(t *testing.T) {
	src := `[
  { "name": "top", "position": "top" },
  { "name": "side", "position": "left" }
]`
	doc, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if err := doc.SetAtPath([]PathSeg{IdxSeg(1)}, "width", "52"); err != nil {
		t.Fatalf("SetAtPath on array element failed: %v", err)
	}
	if w, ok := doc.Resolve(IdxSeg(1), KeySeg("width")).AsInt(); !ok || w != 52 {
		t.Fatalf("expected width=52, got %d", w)
	}
}
