package ui

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/sanixmon/wcc/internal/jsonc"
	"github.com/sanixmon/wcc/internal/waybar"
)

// ModulesTab provides the searchable module list and beginner-friendly Module Inspector.
type ModulesTab struct {
	listScroll      widget.List
	inspectorScroll widget.List
	searchEd        widget.Editor
	selectedName    string

	listClicks    map[string]*widget.Clickable
	fieldEds      map[string]*widget.Editor
	lastFieldText map[string]string
	fieldErrors   map[string]string
	fieldBools    map[string]*widget.Bool
	enumClicks    map[string]map[string]*widget.Clickable

	extraEds      map[string]*widget.Editor
	lastExtraText map[string]string
	extraErrors   map[string]string
	extraDels     map[string]*widget.Clickable
	newPropKey  widget.Editor
	newPropVal  widget.Editor
	addPropBtn  widget.Clickable

	newModName widget.Editor
	newModBtn  widget.Clickable
	delModBtn  widget.Clickable

	syncedModule string
	syncedBar    int
}

func NewModulesTab() *ModulesTab {
	mt := &ModulesTab{
		listClicks:    make(map[string]*widget.Clickable),
		fieldEds:      make(map[string]*widget.Editor),
		lastFieldText: make(map[string]string),
		fieldErrors:   make(map[string]string),
		fieldBools:    make(map[string]*widget.Bool),
		enumClicks:    make(map[string]map[string]*widget.Clickable),
		extraEds:      make(map[string]*widget.Editor),
		lastExtraText: make(map[string]string),
		extraErrors:   make(map[string]string),
		extraDels:     make(map[string]*widget.Clickable),
		syncedBar:     -1,
	}
	mt.listScroll.Axis = layout.Vertical
	mt.inspectorScroll.Axis = layout.Vertical
	mt.searchEd.SingleLine = true
	mt.newPropKey.SingleLine = true
	mt.newPropVal.SingleLine = true
	mt.newModName.SingleLine = true
	return mt
}

// SelectModule sets the active inspected module.
func (mt *ModulesTab) SelectModule(ws *waybar.Workspace, barIdx int, name string) {
	mt.selectedName = name
	mt.syncInspector(ws, barIdx)
}

func (mt *ModulesTab) ForceResync(ws *waybar.Workspace, barIdx int) {
	mt.syncedModule = ""
	mt.syncInspector(ws, barIdx)
}

func (mt *ModulesTab) syncInspector(ws *waybar.Workspace, barIdx int) {
	if mt.selectedName == "" {
		return
	}
	if mt.syncedModule == mt.selectedName && mt.syncedBar == barIdx {
		return
	}
	mt.syncedModule = mt.selectedName
	mt.syncedBar = barIdx
	mt.fieldEds = make(map[string]*widget.Editor)
	mt.lastFieldText = make(map[string]string)
	mt.fieldErrors = make(map[string]string)
	mt.fieldBools = make(map[string]*widget.Bool)
	mt.enumClicks = make(map[string]map[string]*widget.Clickable)
	mt.extraEds = make(map[string]*widget.Editor)
	mt.lastExtraText = make(map[string]string)
	mt.extraErrors = make(map[string]string)
	mt.extraDels = make(map[string]*widget.Clickable)

	def := ws.FindModule(barIdx, mt.selectedName)
	spec := waybar.LookupModuleSpec(mt.selectedName)
	known := make(map[string]bool)

	for _, f := range spec.Fields {
		known[f.Key] = true
		var node *jsonc.Node
		if def != nil && def.Node != nil {
			node = def.Node.Get(f.Key)
		}
		switch f.Type {
		case waybar.FieldBool:
			b := &widget.Bool{}
			if node != nil {
				if bv, ok := node.AsBool(); ok {
					b.Value = bv
				}
			}
			mt.fieldBools[f.Key] = b
		case waybar.FieldEnum:
			m := make(map[string]*widget.Clickable)
			for _, opt := range f.Options {
				m[opt] = &widget.Clickable{}
			}
			mt.enumClicks[f.Key] = m
		default:
			ed := &widget.Editor{SingleLine: true}
			txt := nodeToText(node, f.Type)
			mt.lastFieldText[f.Key] = txt
			ed.SetText(txt)
			mt.fieldEds[f.Key] = ed
		}
	}

	if def != nil && def.Node != nil && def.Node.Kind == jsonc.KindObject {
		for _, e := range def.Node.Entries {
			if known[e.Key] {
				continue
			}
			ed := &widget.Editor{SingleLine: true}
			mt.lastExtraText[e.Key] = e.Value.Raw
			ed.SetText(e.Value.Raw)
			mt.extraEds[e.Key] = ed
			mt.extraDels[e.Key] = &widget.Clickable{}
		}
	}
}

// Layout renders the Module Inspector & Builder tab.
func (mt *ModulesTab) Layout(gtx layout.Context, th *material.Theme, pal Palette, ws *waybar.Workspace, barIdx int) string {
	var statusMsg string
	defs := ws.DefinedModules(barIdx)
	if mt.selectedName == "" && len(defs) > 0 {
		mt.SelectModule(ws, barIdx, defs[0].Name)
	}
	mt.syncInspector(ws, barIdx)

	if mt.newModBtn.Clicked(gtx) {
		name := strings.TrimSpace(mt.newModName.Text())
		if name != "" {
			if !strings.Contains(name, "/") && !strings.Contains(name, "#") {
				name = "custom/" + name
			}
			spec := waybar.LookupModuleSpec(name)
			_ = ws.CreateModule(barIdx, name, spec.DefaultConfig, "")
			mt.newModName.SetText("")
			mt.SelectModule(ws, barIdx, name)
			mt.ForceResync(ws, barIdx)
			statusMsg = fmt.Sprintf("Created module %s", name)
			defs = ws.DefinedModules(barIdx)
		}
	}

	q := strings.ToLower(strings.TrimSpace(mt.searchEd.Text()))
	var filtered []*waybar.ModuleDef
	for _, d := range defs {
		if q == "" || strings.Contains(strings.ToLower(d.Name), q) {
			filtered = append(filtered, d)
		}
	}

	for _, d := range filtered {
		clk, ok := mt.listClicks[d.Name]
		if !ok {
			clk = &widget.Clickable{}
			mt.listClicks[d.Name] = clk
		}
		if clk.Clicked(gtx) {
			mt.SelectModule(ws, barIdx, d.Name)
		}
	}

	layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
		// Left sidebar: Module list + quick create
		layout.Flexed(0.32, func(gtx layout.Context) layout.Dimensions {
			return surfaceBox(gtx, pal.Surface, color.NRGBA{}, sp12, sp12, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return inputFieldBox(gtx, th, pal, &mt.searchEd, "Filter modules...")
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(sp8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						canCreate := strings.TrimSpace(mt.newModName.Text()) != ""
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return inputFieldBox(gtx, th, pal, &mt.newModName, "custom/name or group/name")
							}),
							layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return compactButton(gtx, th, &mt.newModBtn, "Create", pal.Accent, pal.AccentFg, color.NRGBA{}, canCreate)
							}),
						)
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(sp8)}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						if len(filtered) == 0 {
							empty := material.Label(th, 14, "No modules match that filter.")
							empty.Color = pal.TextMuted
							return empty.Layout(gtx)
						}
						return material.List(th, &mt.listScroll).Layout(gtx, len(filtered), func(gtx layout.Context, idx int) layout.Dimensions {
							d := filtered[idx]
							clk := mt.listClicks[d.Name]
							bg := pal.Bg
							border := color.NRGBA{}
							if d.Name == mt.selectedName {
								bg = pal.SurfaceHigh
								border = pal.Accent
							}
							return layout.Inset{Bottom: unit.Dp(sp4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return clk.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return surfaceBox(gtx, bg, border, sp4, sp8, func(gtx layout.Context) layout.Dimensions {
										return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(gtx,
											layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
												lbl := material.Label(th, 14, d.Name)
												lbl.Color = pal.Text
												lbl.Font.Weight = font.Medium
												lbl.MaxLines = 1
												return lbl.Layout(gtx)
											}),
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												return smallBadge(gtx, th, d.File.RelName, pal.Surface, pal.TextMuted)
											}),
										)
									})
								})
							})
						})
					}),
				)
			})
		}),
		layout.Rigid(layout.Spacer{Width: unit.Dp(sp12)}.Layout),
		// Right pane: Module Inspector
		layout.Flexed(0.68, func(gtx layout.Context) layout.Dimensions {
			return surfaceBox(gtx, pal.Surface, color.NRGBA{}, sp12, sp12, func(gtx layout.Context) layout.Dimensions {
				def := ws.FindModule(barIdx, mt.selectedName)
				if def == nil {
					lbl := material.Label(th, 14, "Select a module from the list to inspect or edit its options.")
					lbl.Color = pal.TextMuted
					return lbl.Layout(gtx)
				}
				spec := waybar.LookupModuleSpec(def.Name)

				if mt.delModBtn.Clicked(gtx) {
					name := def.Name
					_ = ws.DeleteModuleDefinition(barIdx, name)
					mt.selectedName = ""
					mt.ForceResync(ws, barIdx)
					statusMsg = fmt.Sprintf("Deleted definition for %s", name)
					return layout.Dimensions{}
				}
				if mt.addPropBtn.Clicked(gtx) {
					k := strings.TrimSpace(mt.newPropKey.Text())
					v := strings.TrimSpace(mt.newPropVal.Text())
					if k != "" {
						_ = ws.SetModuleProp(barIdx, def.Name, k, parseSmartScalar(v))
						mt.newPropKey.SetText("")
						mt.newPropVal.SetText("")
						mt.ForceResync(ws, barIdx)
						statusMsg = fmt.Sprintf("Set %s.%s", def.Name, k)
					}
				}

				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												t := material.Label(th, 18, def.Name)
												t.Color = pal.Text
												t.Font.Weight = font.SemiBold
												return t.Layout(gtx)
											}),
											layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												return smallBadge(gtx, th, spec.Category, withAlpha(pal.Accent, 70), pal.Text)
											}),
											layout.Rigid(layout.Spacer{Width: unit.Dp(sp4)}.Layout),
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												return smallBadge(gtx, th, def.File.RelName, pal.SurfaceHigh, pal.TextMuted)
											}),
										)
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										d := material.Label(th, 12, spec.Title+". "+spec.Description)
										d.Color = pal.TextMuted
										return layout.Inset{Top: unit.Dp(sp4)}.Layout(gtx, d.Layout)
									}),
								)
							}),
							layout.Rigid(layout.Spacer{Width: unit.Dp(sp12)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								canDelete := def.Node != nil
								return compactButton(gtx, th, &mt.delModBtn, "Delete definition", pal.SurfaceHigh, pal.Danger, color.NRGBA{}, canDelete)
							}),
						)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: unit.Dp(sp8), Bottom: unit.Dp(sp12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return hRule(gtx, pal.Border)
						})
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						var extraKeys []string
						for k := range mt.extraEds {
							extraKeys = append(extraKeys, k)
						}
						sortStrings(extraKeys)
						total := len(spec.Fields) + len(extraKeys) + 1
						return material.List(th, &mt.inspectorScroll).Layout(gtx, total, func(gtx layout.Context, idx int) layout.Dimensions {
							if idx < len(spec.Fields) {
								return mt.layoutSchemaField(gtx, th, pal, ws, barIdx, def, spec.Fields[idx])
							}
							eIdx := idx - len(spec.Fields)
							if eIdx < len(extraKeys) {
								return mt.layoutExtraField(gtx, th, pal, ws, barIdx, def, extraKeys[eIdx])
							}
							return mt.layoutAddPropertyRow(gtx, th, pal)
						})
					}),
				)
			})
		}),
	)

	return statusMsg
}

func (mt *ModulesTab) layoutSchemaField(gtx layout.Context, th *material.Theme, pal Palette, ws *waybar.Workspace, barIdx int, def *waybar.ModuleDef, f waybar.FieldSpec) layout.Dimensions {
	return layout.Inset{Bottom: unit.Dp(sp12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						l := material.Label(th, 14, f.Label)
						l.Color = pal.Text
						l.Font.Weight = font.Medium
						return l.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						k := material.Label(th, 12, f.Key)
						k.Color = pal.TextMuted
						k.Font.Typeface = "Geist Mono"
						return k.Layout(gtx)
					}),
				)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				info := f.Description
				if f.Placeholders != "" {
					if info != "" {
						info += "  Tokens: " + f.Placeholders
					} else {
						info = "Tokens: " + f.Placeholders
					}
				}
				if info == "" {
					return layout.Dimensions{}
				}
				d := material.Label(th, 12, info)
				d.Color = pal.TextMuted
				return layout.Inset{Top: unit.Dp(sp2), Bottom: unit.Dp(sp4)}.Layout(gtx, d.Layout)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				switch f.Type {
				case waybar.FieldBool:
					b := mt.fieldBools[f.Key]
					if b.Update(gtx) {
						_ = ws.SetModuleProp(barIdx, def.Name, f.Key, b.Value)
					}
					sw := material.Switch(th, b, f.Label)
					sw.Color.Enabled = pal.Accent
					sw.Color.Disabled = pal.SurfaceHigh
					return sw.Layout(gtx)
				case waybar.FieldEnum:
					cur := ""
					if def.Node != nil {
						if s, ok := def.Node.Get(f.Key).AsString(); ok {
							cur = s
						}
					}
					var btns []layout.FlexChild
					for _, opt := range f.Options {
						option := opt
						clk := mt.enumClicks[f.Key][option]
						if clk.Clicked(gtx) {
							if option == "" {
								_ = ws.DeleteModuleProp(barIdx, def.Name, f.Key)
							} else {
								_ = ws.SetModuleProp(barIdx, def.Name, f.Key, option)
							}
						}
						lbl := option
						if lbl == "" {
							lbl = "Default"
						}
						bg, fg := pal.SurfaceHigh, pal.Text
						if cur == option {
							bg, fg = pal.Accent, pal.AccentFg
						}
						btns = append(btns, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Right: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return compactButton(gtx, th, clk, lbl, bg, fg, color.NRGBA{}, true)
							})
						}))
					}
					return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, btns...)
				default:
					ed := mt.fieldEds[f.Key]
					for {
						ev, ok := ed.Update(gtx)
						if !ok {
							break
						}
						if _, isChange := ev.(widget.ChangeEvent); isChange {
							txt := ed.Text()
							if txt != mt.lastFieldText[f.Key] {
								mt.lastFieldText[f.Key] = txt
								mt.applyModuleField(ws, barIdx, def.Name, f, txt)
							}
						}
					}
					return validatedInputBox(gtx, th, pal, ed, f.Placeholder, mt.fieldErrors[f.Key])
				}
			}),
		)
	})
}

func (mt *ModulesTab) layoutExtraField(gtx layout.Context, th *material.Theme, pal Palette, ws *waybar.Workspace, barIdx int, def *waybar.ModuleDef, key string) layout.Dimensions {
	ed := mt.extraEds[key]
	delBtn := mt.extraDels[key]

	if delBtn.Clicked(gtx) {
		_ = ws.DeleteModuleProp(barIdx, def.Name, key)
		mt.ForceResync(ws, barIdx)
		return layout.Dimensions{}
	}
	for {
		ev, ok := ed.Update(gtx)
		if !ok {
			break
		}
		if _, isChange := ev.(widget.ChangeEvent); isChange {
			txt := ed.Text()
			if txt == mt.lastExtraText[key] {
				continue
			}
			mt.lastExtraText[key] = txt
			raw := strings.TrimSpace(txt)
			if raw == "" {
				delete(mt.extraErrors, key)
				_ = ws.DeleteModuleProp(barIdx, def.Name, key)
			} else if _, err := jsonc.Parse(raw); err != nil {
				mt.extraErrors[key] = "Invalid JSONC value: " + err.Error()
			} else {
				delete(mt.extraErrors, key)
				modPath := append(append([]jsonc.PathSeg(nil), def.Parent...), jsonc.KeySeg(def.Name))
				_ = def.File.Doc.SetAtPath(modPath, key, raw)
			}
		}
	}

	return layout.Inset{Bottom: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						l := material.Label(th, 14, key+" (raw JSONC)")
						l.Color = pal.Text
						l.Font.Typeface = "Geist Mono"
						return l.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return compactButton(gtx, th, delBtn, "Remove", pal.SurfaceHigh, pal.Danger, color.NRGBA{}, true)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(sp4)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return validatedInputBox(gtx, th, pal, ed, "JSON literal", mt.extraErrors[key])
			}),
		)
	})
}

func (mt *ModulesTab) layoutAddPropertyRow(gtx layout.Context, th *material.Theme, pal Palette) layout.Dimensions {
	canAdd := strings.TrimSpace(mt.newPropKey.Text()) != ""
	return layout.Inset{Top: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return surfaceBox(gtx, pal.Bg, color.NRGBA{}, sp8, sp12, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					l := material.Label(th, 14, "Add custom property")
					l.Color = pal.Text
					l.Font.Weight = font.SemiBold
					return l.Layout(gtx)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(sp8)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(0.4, func(gtx layout.Context) layout.Dimensions {
							return inputFieldBox(gtx, th, pal, &mt.newPropKey, "key (e.g. max-length)")
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
						layout.Flexed(0.45, func(gtx layout.Context) layout.Dimensions {
							return inputFieldBox(gtx, th, pal, &mt.newPropVal, "value (e.g. 25, true, text)")
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return compactButton(gtx, th, &mt.addPropBtn, "Add", pal.Accent, pal.AccentFg, color.NRGBA{}, canAdd)
						}),
					)
				}),
			)
		})
	})
}

func (mt *ModulesTab) applyModuleField(ws *waybar.Workspace, barIdx int, modName string, f waybar.FieldSpec, raw string) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		delete(mt.fieldErrors, f.Key)
		_ = ws.DeleteModuleProp(barIdx, modName, f.Key)
		return
	}
	switch f.Type {
	case waybar.FieldInt:
		v, err := strconv.Atoi(trimmed)
		if err != nil {
			mt.fieldErrors[f.Key] = "Enter a whole number."
			return
		}
		delete(mt.fieldErrors, f.Key)
		_ = ws.SetModuleProp(barIdx, modName, f.Key, v)
	case waybar.FieldFloat:
		v, err := strconv.ParseFloat(trimmed, 64)
		if err != nil {
			mt.fieldErrors[f.Key] = "Enter a valid decimal number."
			return
		}
		delete(mt.fieldErrors, f.Key)
		_ = ws.SetModuleProp(barIdx, modName, f.Key, v)
	case waybar.FieldStringList:
		delete(mt.fieldErrors, f.Key)
		parts := strings.Split(trimmed, ",")
		var out []string
		for _, p := range parts {
			if t := strings.TrimSpace(p); t != "" {
				out = append(out, t)
			}
		}
		_ = ws.SetModuleProp(barIdx, modName, f.Key, out)
	default:
		delete(mt.fieldErrors, f.Key)
		_ = ws.SetModuleProp(barIdx, modName, f.Key, raw)
	}
}

func nodeToText(n *jsonc.Node, ft waybar.FieldType) string {
	if n == nil {
		return ""
	}
	switch ft {
	case waybar.FieldInt, waybar.FieldFloat:
		return n.Raw
	case waybar.FieldStringList:
		if list, ok := n.AsStringSlice(); ok {
			return strings.Join(list, ", ")
		}
		if s, ok := n.AsString(); ok {
			return s
		}
		return n.Raw
	default:
		if s, ok := n.AsString(); ok {
			return s
		}
		return n.Raw
	}
}

func parseSmartScalar(v string) any {
	if v == "true" {
		return true
	}
	if v == "false" {
		return false
	}
	if i, err := strconv.Atoi(v); err == nil {
		return i
	}
	if f, err := strconv.ParseFloat(v, 64); err == nil {
		return f
	}
	return v
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
