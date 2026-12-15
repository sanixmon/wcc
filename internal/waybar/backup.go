package waybar

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// BackupEntry describes one saved configuration snapshot.
type BackupEntry struct {
	ID        string    `json:"id"`
	Dir       string    `json:"dir"`
	CreatedAt time.Time `json:"created_at"`
	Reason    string    `json:"reason"`
	ConfigDir string    `json:"config_dir"`
	Files     []string  `json:"files"`
}

// BackupRoot returns `$XDG_STATE_HOME/wcc/backups` (default `~/.local/state/wcc/backups`).
func BackupRoot() (string, error) {
	if st := os.Getenv("XDG_STATE_HOME"); st != "" {
		return filepath.Join(st, "wcc", "backups"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "state", "wcc", "backups"), nil
}

// CreateBackup snapshots all files currently on disk for ws into a timestamped backup directory.
func CreateBackup(ws *Workspace, reason string) (*BackupEntry, error) {
	root, err := BackupRoot()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	id := now.Format("20060102-150405.000")
	bDir := filepath.Join(root, id)
	if err := os.MkdirAll(bDir, 0o755); err != nil {
		return nil, err
	}

	entry := &BackupEntry{
		ID:        id,
		Dir:       bDir,
		CreatedAt: now,
		Reason:    reason,
		ConfigDir: ws.Dir,
	}

	copyFile := func(srcPath, relName string) error {
		data, err := os.ReadFile(srcPath)
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		dst := filepath.Join(bDir, relName)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return err
		}
		entry.Files = append(entry.Files, relName)
		return nil
	}

	for _, cf := range ws.AllJSONC {
		if err := copyFile(cf.Path, cf.RelName); err != nil {
			return nil, err
		}
	}
	for _, cf := range ws.AllCSS {
		if err := copyFile(cf.Path, cf.RelName); err != nil {
			return nil, err
		}
	}

	meta, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(bDir, "manifest.json"), meta, 0o644); err != nil {
		return nil, err
	}
	return entry, nil
}

// ListBackups returns all saved backups sorted newest-first.
func ListBackups() ([]BackupEntry, error) {
	root, err := BackupRoot()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []BackupEntry
	for _, de := range entries {
		if !de.IsDir() {
			continue
		}
		bDir := filepath.Join(root, de.Name())
		mPath := filepath.Join(bDir, "manifest.json")
		data, err := os.ReadFile(mPath)
		if err != nil {
			continue
		}
		var be BackupEntry
		if err := json.Unmarshal(data, &be); err != nil {
			continue
		}
		be.Dir = bDir
		out = append(out, be)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

// RestoreBackup restores a backup snapshot back to its Waybar config directory.
func RestoreBackup(entry *BackupEntry) error {
	if entry == nil {
		return fmt.Errorf("nil backup entry")
	}
	for _, rel := range entry.Files {
		src := filepath.Join(entry.Dir, rel)
		dst := filepath.Join(entry.ConfigDir, rel)
		data, err := os.ReadFile(src)
		if err != nil {
			return fmt.Errorf("read backup file %s: %w", rel, err)
		}
		if err := writeAtomic(dst, data); err != nil {
			return fmt.Errorf("restore %s: %w", rel, err)
		}
	}
	return nil
}

func writeAtomic(targetPath string, data []byte) error {
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".wcc-tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpPath, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, targetPath); err != nil {
		return err
	}
	cleanup = false
	return nil
}
