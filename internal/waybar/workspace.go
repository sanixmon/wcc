// Package waybar manages Waybar configuration discovery, multi-file editing, diffs, backups, and reloading.
package waybar

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/sanixmon/wcc/internal/css"
	"github.com/sanixmon/wcc/internal/jsonc"
)

// ConfigFile represents one JSONC configuration file (main config or an included file).
type ConfigFile struct {
	Path           string
	RelName        string
	IsMain         bool
	OriginalSource string
	Doc            *jsonc.Document
}

// CSSFile represents one CSS stylesheet (style.css or an @import-ed stylesheet such as colors.css).
type CSSFile struct {
	Path           string
	RelName        string
	IsMain         bool
	OriginalSource string
	Sheet          *css.Stylesheet
}

// ModuleDef tracks a module's parsed definition and which JSONC file owns it.
type ModuleDef struct {
	Name      string
	File      *ConfigFile
	Parent    []jsonc.PathSeg // path inside File.Doc to the object containing this module key
	Node      *jsonc.Node
	IsFromInc bool
}

// Workspace holds an active editing session for a Waybar configuration directory.
type Workspace struct {
	Dir         string
	MainConfig  *ConfigFile
	Includes    []*ConfigFile
	AllJSONC    []*ConfigFile
	MainCSS     *CSSFile
	ImportedCSS []*CSSFile
	AllCSS      []*CSSFile
	IsMultiBar  bool
}

// FileDiff holds a human-readable line diff for a modified file.
type FileDiff struct {
	RelName string
	Path    string
	Added   int
	Removed int
	Lines   []DiffLine
}

// DiffLine represents a single line in a unified-style diff preview.
type DiffLine struct {
	Kind byte // ' ', '+', '-'
	Text string
}

// DiscoverConfigDir resolves the Waybar configuration directory.
func DiscoverConfigDir(override string) (string, error) {
	if override != "" {
		abs, err := filepath.Abs(expandHome(override))
		if err != nil {
			return "", err
		}
		return abs, nil
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		p := filepath.Join(xdg, "waybar")
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			return p, nil
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "waybar"), nil
}

// LoadWorkspace loads config.jsonc/config, included JSONC files, style.css, and imported CSS files.
func LoadWorkspace(dir string) (*Workspace, error) {
	ws := &Workspace{Dir: dir}

	mainCfgPath := filepath.Join(dir, "config.jsonc")
	if _, err := os.Stat(mainCfgPath); err != nil {
		alt := filepath.Join(dir, "config")
		if _, err2 := os.Stat(alt); err2 == nil {
			mainCfgPath = alt
		} else {
			return nil, fmt.Errorf("no config.jsonc or config found in %s", dir)
		}
	}

	mainData, err := os.ReadFile(mainCfgPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", mainCfgPath, err)
	}
	mainDoc, err := jsonc.Parse(string(mainData))
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", mainCfgPath, err)
	}
	mainCF := &ConfigFile{
		Path:           mainCfgPath,
		RelName:        relOrBase(dir, mainCfgPath),
		IsMain:         true,
		OriginalSource: string(mainData),
		Doc:            mainDoc,
	}
	ws.MainConfig = mainCF
	ws.AllJSONC = append(ws.AllJSONC, mainCF)
	ws.IsMultiBar = mainDoc.Root.Kind == jsonc.KindArray

	// Discover includes across single bar or multi-bar array.
	seenInc := map[string]bool{mainCfgPath: true}
	var incPaths []string
	for i := 0; i < ws.BarCount(); i++ {
		bar := ws.BarNode(i)
		if inc := bar.Get("include"); inc != nil {
			if list, ok := inc.AsStringSlice(); ok {
				incPaths = append(incPaths, list...)
			}
		}
	}
	for _, rawInc := range incPaths {
		resolved := expandHome(rawInc)
		if !filepath.IsAbs(resolved) {
			resolved = filepath.Join(dir, resolved)
		}
		resolved = filepath.Clean(resolved)
		if seenInc[resolved] {
			continue
		}
		seenInc[resolved] = true
		b, err := os.ReadFile(resolved)
		if err != nil {
			continue
		}
		doc, err := jsonc.Parse(string(b))
		if err != nil {
			return nil, fmt.Errorf("parse include %s: %w", resolved, err)
		}
		cf := &ConfigFile{
			Path:           resolved,
			RelName:        relOrBase(dir, resolved),
			OriginalSource: string(b),
			Doc:            doc,
		}
		ws.Includes = append(ws.Includes, cf)
		ws.AllJSONC = append(ws.AllJSONC, cf)
	}

	// Discover style.css and @import stylesheets (e.g. colors.css).
	stylePath := filepath.Join(dir, "style.css")
	if b, err := os.ReadFile(stylePath); err == nil {
		ss, err := css.Parse(string(b))
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", stylePath, err)
		}
		mainCSS := &CSSFile{
			Path:           stylePath,
			RelName:        relOrBase(dir, stylePath),
			IsMain:         true,
			OriginalSource: string(b),
			Sheet:          ss,
		}
		ws.MainCSS = mainCSS
		ws.AllCSS = append(ws.AllCSS, mainCSS)

		seenCSS := map[string]bool{stylePath: true}
		for _, imp := range ss.Imports {
			if imp == "" {
				continue
			}
			impPath := expandHome(imp)
			if !filepath.IsAbs(impPath) {
				impPath = filepath.Join(filepath.Dir(stylePath), impPath)
			}
			impPath = filepath.Clean(impPath)
			if seenCSS[impPath] {
				continue
			}
			seenCSS[impPath] = true
			ib, err := os.ReadFile(impPath)
			if err != nil {
				continue
			}
			iss, err := css.Parse(string(ib))
			if err != nil {
				return nil, fmt.Errorf("parse imported css %s: %w", impPath, err)
			}
			cf := &CSSFile{
				Path:           impPath,
				RelName:        relOrBase(dir, impPath),
				OriginalSource: string(ib),
				Sheet:          iss,
			}
			ws.ImportedCSS = append(ws.ImportedCSS, cf)
			ws.AllCSS = append(ws.AllCSS, cf)
		}
	}

	return ws, nil
}

// BarCount returns the number of bar definitions in the main config.
func (ws *Workspace) BarCount() int {
	if ws.MainConfig == nil || ws.MainConfig.Doc == nil || ws.MainConfig.Doc.Root == nil {
		return 0
	}
	if ws.MainConfig.Doc.Root.Kind == jsonc.KindArray {
		return len(ws.MainConfig.Doc.Root.Elements)
	}
	return 1
}

// BarPath returns the JSONC path prefix to barIdx.
func (ws *Workspace) BarPath(barIdx int) []jsonc.PathSeg {
	if ws.IsMultiBar {
		return []jsonc.PathSeg{jsonc.IdxSeg(barIdx)}
	}
	return nil
}

// BarNode returns the root JSONC object for barIdx.
func (ws *Workspace) BarNode(barIdx int) *jsonc.Node {
	if ws.MainConfig == nil || ws.MainConfig.Doc == nil {
		return nil
	}
	if ws.IsMultiBar {
		return ws.MainConfig.Doc.Root.Index(barIdx)
	}
	return ws.MainConfig.Doc.Root
}

// BarLabel returns a friendly label for barIdx.
func (ws *Workspace) BarLabel(barIdx int) string {
	n := ws.BarNode(barIdx)
	if name, ok := n.Get("name").AsString(); ok && name != "" {
		return fmt.Sprintf("Bar #%d (%s)", barIdx+1, name)
	}
	if pos, ok := n.Get("position").AsString(); ok && pos != "" {
		return fmt.Sprintf("Bar #%d (%s)", barIdx+1, pos)
	}
	return fmt.Sprintf("Bar #%d", barIdx+1)
}

// GetBarProp returns a raw property node from barIdx (falling back to includes if not in bar).
func (ws *Workspace) GetBarProp(barIdx int, key string) *jsonc.Node {
	if b := ws.BarNode(barIdx); b != nil {
		if v := b.Get(key); v != nil {
			return v
		}
	}
	for _, inc := range ws.Includes {
		if v := inc.Doc.Root.Get(key); v != nil {
			return v
		}
	}
	return nil
}

// SetBarProp sets a top-level bar property on barIdx in the main config.
func (ws *Workspace) SetBarProp(barIdx int, key string, val any) error {
	lit, err := jsonc.MarshalPretty(val)
	if err != nil {
		return err
	}
	return ws.MainConfig.Doc.SetAtPath(ws.BarPath(barIdx), key, lit)
}

// DeleteBarProp removes a top-level bar property from barIdx.
func (ws *Workspace) DeleteBarProp(barIdx int, key string) error {
	return ws.MainConfig.Doc.DeleteAtPath(ws.BarPath(barIdx), key)
}

// GetBarModules returns the module list for slot ("modules-left", "modules-center", "modules-right").
func (ws *Workspace) GetBarModules(barIdx int, slot string) []string {
	n := ws.GetBarProp(barIdx, slot)
	if n == nil {
		return nil
	}
	list, ok := n.AsStringSlice()
	if !ok {
		return nil
	}
	return list
}

// SetBarModules updates the module list for slot on barIdx.
func (ws *Workspace) SetBarModules(barIdx int, slot string, modules []string) error {
	if modules == nil {
		modules = []string{}
	}
	return ws.SetBarProp(barIdx, slot, modules)
}

// IsBarKey returns true if key is a Waybar bar-level setting rather than a module definition.
func IsBarKey(key string) bool {
	switch key {
	case "layer", "output", "position", "height", "width",
		"margin", "margin-top", "margin-bottom", "margin-left", "margin-right",
		"spacing", "name", "mode", "exclusive", "passthrough",
		"gtk-layer-shell", "ipc", "id", "include", "reload_style_on_change",
		"fixed-center", "start_hidden", "modifier-reset",
		"modules-left", "modules-center", "modules-right":
		return true
	}
	return false
}

// DefinedModules returns all module definitions visible to barIdx, mapping each module to its owning file.
func (ws *Workspace) DefinedModules(barIdx int) []*ModuleDef {
	byName := make(map[string]*ModuleDef)
	var order []string

	// First inspect included files (lowest precedence, overwritten by bar object if duplicated).
	for _, inc := range ws.Includes {
		if inc.Doc == nil || inc.Doc.Root == nil || inc.Doc.Root.Kind != jsonc.KindObject {
			continue
		}
		for _, e := range inc.Doc.Root.Entries {
			if IsBarKey(e.Key) {
				continue
			}
			if _, exists := byName[e.Key]; !exists {
				order = append(order, e.Key)
			}
			byName[e.Key] = &ModuleDef{
				Name:      e.Key,
				File:      inc,
				Parent:    nil,
				Node:      e.Value,
				IsFromInc: true,
			}
		}
	}

	// Then inspect the bar object itself.
	if bar := ws.BarNode(barIdx); bar != nil && bar.Kind == jsonc.KindObject {
		barPath := ws.BarPath(barIdx)
		for _, e := range bar.Entries {
			if IsBarKey(e.Key) {
				continue
			}
			if _, exists := byName[e.Key]; !exists {
				order = append(order, e.Key)
			}
			byName[e.Key] = &ModuleDef{
				Name:      e.Key,
				File:      ws.MainConfig,
				Parent:    barPath,
				Node:      e.Value,
				IsFromInc: false,
			}
		}
	}

	// Also include any module referenced in modules-left/center/right or group/* even if not yet configured.
	ensureRef := func(name string) {
		if _, ok := byName[name]; ok {
			return
		}
		order = append(order, name)
		targetFile := ws.defaultModuleFile(barIdx)
		var parent []jsonc.PathSeg
		if targetFile == ws.MainConfig {
			parent = ws.BarPath(barIdx)
		}
		byName[name] = &ModuleDef{
			Name:      name,
			File:      targetFile,
			Parent:    parent,
			Node:      nil,
			IsFromInc: targetFile != ws.MainConfig,
		}
	}
	for _, slot := range []string{"modules-left", "modules-center", "modules-right"} {
		for _, name := range ws.GetBarModules(barIdx, slot) {
			ensureRef(name)
		}
	}
	for _, name := range append([]string(nil), order...) {
		def := byName[name]
		if def != nil && def.Node != nil && strings.HasPrefix(name, "group/") {
			if mods, ok := def.Node.Get("modules").AsStringSlice(); ok {
				for _, child := range mods {
					ensureRef(child)
				}
			}
		}
	}

	sort.SliceStable(order, func(i, j int) bool {
		return order[i] < order[j]
	})
	out := make([]*ModuleDef, 0, len(order))
	for _, name := range order {
		out = append(out, byName[name])
	}
	return out
}

// FindModule returns the ModuleDef for moduleName in barIdx.
func (ws *Workspace) FindModule(barIdx int, moduleName string) *ModuleDef {
	for _, m := range ws.DefinedModules(barIdx) {
		if m.Name == moduleName {
			return m
		}
	}
	return nil
}

func (ws *Workspace) defaultModuleFile(barIdx int) *ConfigFile {
	if len(ws.Includes) > 0 && ws.Includes[0].Doc.Root.Kind == jsonc.KindObject {
		return ws.Includes[0]
	}
	return ws.MainConfig
}

// SetModuleProp sets a property on moduleName, creating the module object in its target file if needed.
func (ws *Workspace) SetModuleProp(barIdx int, moduleName, prop string, val any) error {
	def := ws.FindModule(barIdx, moduleName)
	if def == nil {
		target := ws.defaultModuleFile(barIdx)
		var parent []jsonc.PathSeg
		if target == ws.MainConfig {
			parent = ws.BarPath(barIdx)
		}
		def = &ModuleDef{Name: moduleName, File: target, Parent: parent}
	}

	if def.Node == nil {
		initObj := map[string]any{prop: val}
		lit, err := jsonc.MarshalPretty(initObj)
		if err != nil {
			return err
		}
		return def.File.Doc.SetAtPath(def.Parent, moduleName, lit)
	}

	lit, err := jsonc.MarshalPretty(val)
	if err != nil {
		return err
	}
	modPath := append(append([]jsonc.PathSeg(nil), def.Parent...), jsonc.KeySeg(moduleName))
	return def.File.Doc.SetAtPath(modPath, prop, lit)
}

// DeleteModuleProp removes a property from moduleName.
func (ws *Workspace) DeleteModuleProp(barIdx int, moduleName, prop string) error {
	def := ws.FindModule(barIdx, moduleName)
	if def == nil || def.Node == nil {
		return nil
	}
	modPath := append(append([]jsonc.PathSeg(nil), def.Parent...), jsonc.KeySeg(moduleName))
	return def.File.Doc.DeleteAtPath(modPath, prop)
}

// CreateModule defines a new module object (and optionally adds it to a bar slot).
func (ws *Workspace) CreateModule(barIdx int, moduleName string, initial map[string]any, slot string) error {
	if initial == nil {
		initial = map[string]any{}
	}
	target := ws.defaultModuleFile(barIdx)
	var parent []jsonc.PathSeg
	if target == ws.MainConfig {
		parent = ws.BarPath(barIdx)
	}
	lit, err := jsonc.MarshalPretty(initial)
	if err != nil {
		return err
	}
	if err := target.Doc.SetAtPath(parent, moduleName, lit); err != nil {
		return err
	}
	if slot != "" {
		cur := ws.GetBarModules(barIdx, slot)
		cur = append(cur, moduleName)
		if err := ws.SetBarModules(barIdx, slot, cur); err != nil {
			return err
		}
	}
	return nil
}

// DeleteModuleDefinition deletes a module object from its owning JSONC file.
func (ws *Workspace) DeleteModuleDefinition(barIdx int, moduleName string) error {
	def := ws.FindModule(barIdx, moduleName)
	if def == nil || def.Node == nil {
		return nil
	}
	return def.File.Doc.DeleteAtPath(def.Parent, moduleName)
}

// TokenMap returns all @define-color variables merged across imported CSS and main style.css.
func (ws *Workspace) TokenMap() map[string]string {
	sheets := make([]*css.Stylesheet, 0, len(ws.AllCSS))
	for _, cf := range ws.ImportedCSS {
		sheets = append(sheets, cf.Sheet)
	}
	if ws.MainCSS != nil {
		sheets = append(sheets, ws.MainCSS.Sheet)
	}
	return css.BuildTokenMap(sheets...)
}

// UpdateRawFile validates and applies raw text edits to a file in the workspace.
func (ws *Workspace) UpdateRawFile(path string, newSource string) error {
	for _, cf := range ws.AllJSONC {
		if cf.Path == path {
			parsed, err := jsonc.Parse(newSource)
			if err != nil {
				return err
			}
			cf.Doc = parsed
			return nil
		}
	}
	for _, cf := range ws.AllCSS {
		if cf.Path == path {
			parsed, err := css.Parse(newSource)
			if err != nil {
				return err
			}
			cf.Sheet = parsed
			return nil
		}
	}
	return fmt.Errorf("file %s not in workspace", path)
}

// HasChanges returns true if any JSONC or CSS file differs from its loaded original content.
func (ws *Workspace) HasChanges() bool {
	for _, cf := range ws.AllJSONC {
		if cf.Doc.Source != cf.OriginalSource {
			return true
		}
	}
	for _, cf := range ws.AllCSS {
		if cf.Sheet.Source != cf.OriginalSource {
			return true
		}
	}
	return false
}

// ComputeDiffs computes line diffs for every modified file in the workspace.
func (ws *Workspace) ComputeDiffs() []FileDiff {
	var diffs []FileDiff
	for _, cf := range ws.AllJSONC {
		if cf.Doc.Source != cf.OriginalSource {
			diffs = append(diffs, diffText(cf.RelName, cf.Path, cf.OriginalSource, cf.Doc.Source))
		}
	}
	for _, cf := range ws.AllCSS {
		if cf.Sheet.Source != cf.OriginalSource {
			diffs = append(diffs, diffText(cf.RelName, cf.Path, cf.OriginalSource, cf.Sheet.Source))
		}
	}
	return diffs
}

// MarkSaved updates OriginalSource snapshots after a successful write.
func (ws *Workspace) MarkSaved() {
	for _, cf := range ws.AllJSONC {
		cf.OriginalSource = cf.Doc.Source
	}
	for _, cf := range ws.AllCSS {
		cf.OriginalSource = cf.Sheet.Source
	}
}

// DiscardChanges reverts in-memory documents to their OriginalSource.
func (ws *Workspace) DiscardChanges() error {
	for _, cf := range ws.AllJSONC {
		if cf.Doc.Source != cf.OriginalSource {
			parsed, err := jsonc.Parse(cf.OriginalSource)
			if err != nil {
				return err
			}
			cf.Doc = parsed
		}
	}
	for _, cf := range ws.AllCSS {
		if cf.Sheet.Source != cf.OriginalSource {
			parsed, err := css.Parse(cf.OriginalSource)
			if err != nil {
				return err
			}
			cf.Sheet = parsed
		}
	}
	return nil
}

func expandHome(p string) string {
	if p == "~" {
		if h, err := os.UserHomeDir(); err == nil {
			return h
		}
	}
	if strings.HasPrefix(p, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			return filepath.Join(h, p[2:])
		}
	}
	return p
}

func relOrBase(dir, full string) string {
	if rel, err := filepath.Rel(dir, full); err == nil && !strings.HasPrefix(rel, "..") {
		return rel
	}
	return filepath.Base(full)
}

// diffText computes an LCS line diff with context lines around changes.
func diffText(relName, path, oldSrc, newSrc string) FileDiff {
	a := strings.Split(oldSrc, "\n")
	b := strings.Split(newSrc, "\n")
	m, n := len(a), len(b)

	// Guard huge files with simple line comparison if matrix would exceed ~2M cells.
	if m*n > 2_000_000 {
		fd := FileDiff{RelName: relName, Path: path}
		maxL := max(m, n)
		for i := 0; i < maxL; i++ {
			var oa, nb string
			hasA, hasB := i < m, i < n
			if hasA {
				oa = a[i]
			}
			if hasB {
				nb = b[i]
			}
			if hasA && hasB && oa == nb {
				continue
			}
			if hasA {
				fd.Removed++
				fd.Lines = append(fd.Lines, DiffLine{Kind: '-', Text: oa})
			}
			if hasB {
				fd.Added++
				fd.Lines = append(fd.Lines, DiffLine{Kind: '+', Text: nb})
			}
		}
		return fd
	}

	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}
	for i := m - 1; i >= 0; i-- {
		for j := n - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}

	var all []DiffLine
	i, j := 0, 0
	added, removed := 0, 0
	for i < m && j < n {
		if a[i] == b[j] {
			all = append(all, DiffLine{Kind: ' ', Text: a[i]})
			i++
			j++
		} else if dp[i+1][j] >= dp[i][j+1] {
			all = append(all, DiffLine{Kind: '-', Text: a[i]})
			removed++
			i++
		} else {
			all = append(all, DiffLine{Kind: '+', Text: b[j]})
			added++
			j++
		}
	}
	for i < m {
		all = append(all, DiffLine{Kind: '-', Text: a[i]})
		removed++
		i++
	}
	for j < n {
		all = append(all, DiffLine{Kind: '+', Text: b[j]})
		added++
		j++
	}

	// Keep only changed lines plus 2 context lines around each hunk.
	keep := make([]bool, len(all))
	for idx, dl := range all {
		if dl.Kind != ' ' {
			for k := max(0, idx-2); k <= min(len(all)-1, idx+2); k++ {
				keep[k] = true
			}
		}
	}
	var filtered []DiffLine
	for idx, dl := range all {
		if keep[idx] {
			filtered = append(filtered, dl)
		}
	}
	return FileDiff{
		RelName: relName,
		Path:    path,
		Added:   added,
		Removed: removed,
		Lines:   filtered,
	}
}
