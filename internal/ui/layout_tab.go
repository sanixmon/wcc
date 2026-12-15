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

// LayoutTab manages Bar General Settings and left/center/right module placement.
type LayoutTab struct {
	leftScroll  widget.List
	rightScroll widget.List
	barClicks   []widget.Clickable

	fieldEditors  map[string]*widget.Editor
	lastFieldText map[string]string
	fieldErrors   map[string]string
	fieldBools    map[string]*widget.Bool
	enumClicks    map[string]map[string]*widget.Clickable
	loadedBar     int

	slotClicks  map[string][]*slotRowClicks
	addSlotBtns map[string]*widget.Clickable

	showPicker   bool
	pickerSlot   string
	pickerClose  widget.Clickable
	pickerSearch widget.Editor
	pickerList   widget.List
	pickerItems  []*pickerItem
	customNameEd widget.Editor
	customAddBtn widget.Clickable
}

type slotRowClicks struct {
	up     widget.Clickable
	down   widget.Clickable
	moveA  widget.Clickable
	moveB  widget.Clickable
	edit   widget.Clickable
	remove widget.Clickable
}

type pickerItem struct {
	name  string
	title string
	desc  string
	isNew bool
	spec  waybar.ModuleSpec
	click widget.Clickable
}

func NewLayoutTab() *LayoutTab {
	lt := &LayoutTab{
		fieldEditors:  make(map[string]*widget.Editor),
		lastFieldText: make(map[string]string),
		fieldErrors:   make(map[string]string),
		fieldBools:    make(map[string]*widget.Bool),
		enumClicks:    make(map[string]map[string]*widget.Clickable),
		slotClicks:    make(map[string][]*slotRowClicks),
		addSlotBtns: map[string]*widget.Clickable{
			"modules-left":   {},
			"modules-center": {},
			"modules-right":  {},
		},
		loadedBar: -1,
	}
	lt.leftScroll.Axis = layout.Vertical
	lt.rightScroll.Axis = layout.Vertical
	lt.pickerList.Axis = layout.Vertical
	lt.pickerSearch.SingleLine = true
	lt.customNameEd.SingleLine = true
	return lt
}

func (lt *LayoutTab) syncFields(ws *waybar.Workspace, barIdx int) {
	if lt.loadedBar == barIdx && len(lt.fieldEditors) > 0 {
		return
	}
	lt.ForceSync(ws, barIdx)
}

func (lt *LayoutTab) ForceSync(ws *waybar.Workspace, barIdx int) {
	lt.loadedBar = barIdx
	lt.fieldErrors = make(map[string]string)
	lt.lastFieldText = make(map[string]string)
	for _, f := range waybar.BarFields {
		node := ws.GetBarProp(barIdx, f.Key)
		switch f.Type {
		case waybar.FieldBool:
			b, ok := lt.fieldBools[f.Key]
			if !ok {
				b = &widget.Bool{}
				lt.fieldBools[f.Key] = b
			}
			val := false
			if node != nil {
				if bv, ok := node.AsBool(); ok {
					val = bv
				}
			}
			b.Value = val
		case waybar.FieldEnum:
			if _, ok := lt.enumClicks[f.Key]; !ok {
				lt.enumClicks[f.Key] = make(map[string]*widget.Clickable)
				for _, opt := range f.Options {
					lt.enumClicks[f.Key][opt] = &widget.Clickable{}
				}
			}
		default:
			ed, ok := lt.fieldEditors[f.Key]
			if !ok {
				ed = &widget.Editor{SingleLine: true}
				lt.fieldEditors[f.Key] = ed
			}
			textVal := ""
			if node != nil {
				switch f.Type {
				case waybar.FieldInt, waybar.FieldFloat:
					textVal = node.Raw
				case waybar.FieldStringList:
					if list, ok := node.AsStringSlice(); ok {
						textVal = strings.Join(list, ", ")
					} else if s, ok := node.AsString(); ok {
						textVal = s
					}
				default:
					if s, ok := node.AsString(); ok {
						textVal = s
					} else {
						textVal = node.Raw
					}
				}
			}
			lt.lastFieldText[f.Key] = textVal
			ed.SetText(textVal)
		}
	}
}

// Layout renders the bar layout and slot manager tab.
func (lt *LayoutTab) Layout(gtx layout.Context, th *material.Theme, pal Palette, ws *waybar.Workspace, barIdx int) (int, string, string) {
	lt.syncFields(ws, barIdx)

	var inspectMod string
	var statusMsg string

	barCount := ws.BarCount()
	if len(lt.barClicks) != barCount {
		lt.barClicks = make([]widget.Clickable, barCount)
	}
	for i := 0; i < barCount; i++ {
		if lt.barClicks[i].Clicked(gtx) {
			barIdx = i
			lt.ForceSync(ws, barIdx)
		}
	}

	if lt.showPicker {
		_, msg := lt.layoutPickerPanel(gtx, th, pal, ws, barIdx)
		if msg != "" {
			statusMsg = msg
		}
		return barIdx, inspectMod, statusMsg
	}

	layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if barCount <= 1 {
				return layout.Dimensions{}
			}
			var pills []layout.FlexChild
			for i := 0; i < barCount; i++ {
				idx := i
				bg, fg := pal.SurfaceHigh, pal.Text
				if idx == barIdx {
					bg, fg = pal.Accent, pal.AccentFg
				}
				pills = append(pills, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Right: unit.Dp(sp8), Bottom: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return pillButton(gtx, th, &lt.barClicks[idx], ws.BarLabel(idx), bg, fg, color.NRGBA{})
					})
				}))
			}
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, pills...)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				// Left Pane: Bar settings
				layout.Flexed(0.45, func(gtx layout.Context) layout.Dimensions {
					return surfaceBox(gtx, pal.Surface, color.NRGBA{}, sp12, sp12, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								h := material.Label(th, 16, "Bar appearance and geometry")
								h.Color = pal.Text
								h.Font.Weight = font.SemiBold
								return h.Layout(gtx)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								c := material.Label(th, 12, "Position, layer, or size changes restart Waybar on apply.")
								c.Color = pal.TextMuted
								return layout.Inset{Top: unit.Dp(sp4), Bottom: unit.Dp(sp12)}.Layout(gtx, c.Layout)
							}),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return material.List(th, &lt.leftScroll).Layout(gtx, len(waybar.BarFields), func(gtx layout.Context, idx int) layout.Dimensions {
									return lt.layoutBarField(gtx, th, pal, ws, barIdx, waybar.BarFields[idx])
								})
							}),
						)
					})
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(sp12)}.Layout),
				// Right Pane: Module slots
				layout.Flexed(0.55, func(gtx layout.Context) layout.Dimensions {
					return surfaceBox(gtx, pal.Surface, color.NRGBA{}, sp12, sp12, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								h := material.Label(th, 16, "Module slots")
								h.Color = pal.Text
								h.Font.Weight = font.SemiBold
								return h.Layout(gtx)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								c := material.Label(th, 12, "Reorder modules or move them across bar sections.")
								c.Color = pal.TextMuted
								return layout.Inset{Top: unit.Dp(sp4), Bottom: unit.Dp(sp12)}.Layout(gtx, c.Layout)
							}),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								slots := []string{"modules-left", "modules-center", "modules-right"}
								return material.List(th, &lt.rightScroll).Layout(gtx, len(slots), func(gtx layout.Context, sIdx int) layout.Dimensions {
									dims, mod, msg := lt.layoutSlotSection(gtx, th, pal, ws, barIdx, slots[sIdx])
									if mod != "" {
										inspectMod = mod
									}
									if msg != "" {
										statusMsg = msg
									}
									return dims
								})
							}),
						)
					})
				}),
			)
		}),
	)

	return barIdx, inspectMod, statusMsg
}

func (lt *LayoutTab) layoutBarField(gtx layout.Context, th *material.Theme, pal Palette, ws *waybar.Workspace, barIdx int, f waybar.FieldSpec) layout.Dimensions {
	return layout.Inset{Bottom: unit.Dp(sp12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						lbl := material.Label(th, 14, f.Label)
						lbl.Color = pal.Text
						lbl.Font.Weight = font.Medium
						return lbl.Layout(gtx)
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
				desc := material.Label(th, 12, f.Description)
				desc.Color = pal.TextMuted
				return layout.Inset{Top: unit.Dp(sp2), Bottom: unit.Dp(sp4)}.Layout(gtx, desc.Layout)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				switch f.Type {
				case waybar.FieldBool:
					b := lt.fieldBools[f.Key]
					if b.Update(gtx) {
						_ = ws.SetBarProp(barIdx, f.Key, b.Value)
					}
					sw := material.Switch(th, b, f.Label)
					sw.Color.Enabled = pal.Accent
					sw.Color.Disabled = pal.SurfaceHigh
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(sw.Layout),
						layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							txt := "Disabled"
							if b.Value {
								txt = "Enabled"
							}
							l := material.Label(th, 12, txt)
							l.Color = pal.TextMuted
							return l.Layout(gtx)
						}),
					)
				case waybar.FieldEnum:
					cur := ""
					if n := ws.GetBarProp(barIdx, f.Key); n != nil {
						if s, ok := n.AsString(); ok {
							cur = s
						}
					}
					btns := make([]layout.FlexChild, 0, len(f.Options))
					for _, opt := range f.Options {
						option := opt
						clk := lt.enumClicks[f.Key][option]
						if clk.Clicked(gtx) {
							_ = ws.SetBarProp(barIdx, f.Key, option)
						}
						bg, fg := pal.SurfaceHigh, pal.Text
						if cur == option {
							bg, fg = pal.Accent, pal.AccentFg
						}
						btns = append(btns, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Right: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return compactButton(gtx, th, clk, option, bg, fg, color.NRGBA{}, true)
							})
						}))
					}
					return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, btns...)
				default:
					ed := lt.fieldEditors[f.Key]
					for {
						ev, ok := ed.Update(gtx)
						if !ok {
							break
						}
						if _, isChange := ev.(widget.ChangeEvent); isChange {
							txt := ed.Text()
							if txt != lt.lastFieldText[f.Key] {
								lt.lastFieldText[f.Key] = txt
								lt.applyBarEditor(ws, barIdx, f, txt)
							}
						}
					}
					return validatedInputBox(gtx, th, pal, ed, f.Placeholder, lt.fieldErrors[f.Key])
				}
			}),
		)
	})
}

func (lt *LayoutTab) applyBarEditor(ws *waybar.Workspace, barIdx int, f waybar.FieldSpec, raw string) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		delete(lt.fieldErrors, f.Key)
		_ = ws.DeleteBarProp(barIdx, f.Key)
		return
	}
	switch f.Type {
	case waybar.FieldInt:
		v, err := strconv.Atoi(trimmed)
		if err != nil {
			lt.fieldErrors[f.Key] = "Enter a whole number."
			return
		}
		delete(lt.fieldErrors, f.Key)
		_ = ws.SetBarProp(barIdx, f.Key, v)
	case waybar.FieldFloat:
		v, err := strconv.ParseFloat(trimmed, 64)
		if err != nil {
			lt.fieldErrors[f.Key] = "Enter a valid decimal number."
			return
		}
		delete(lt.fieldErrors, f.Key)
		_ = ws.SetBarProp(barIdx, f.Key, v)
	case waybar.FieldStringList:
		delete(lt.fieldErrors, f.Key)
		parts := strings.Split(trimmed, ",")
		var out []string
		for _, p := range parts {
			if t := strings.TrimSpace(p); t != "" {
				out = append(out, t)
			}
		}
		if len(out) == 1 {
			_ = ws.SetBarProp(barIdx, f.Key, out[0])
		} else {
			_ = ws.SetBarProp(barIdx, f.Key, out)
		}
	default:
		delete(lt.fieldErrors, f.Key)
		_ = ws.SetBarProp(barIdx, f.Key, raw)
	}
}

func (lt *LayoutTab) layoutSlotSection(gtx layout.Context, th *material.Theme, pal Palette, ws *waybar.Workspace, barIdx int, slot string) (layout.Dimensions, string, string) {
	mods := ws.GetBarModules(barIdx, slot)
	rows := lt.slotClicks[slot]
	if len(rows) != len(mods) {
		rows = make([]*slotRowClicks, len(mods))
		for i := range rows {
			rows[i] = &slotRowClicks{}
		}
		lt.slotClicks[slot] = rows
	}

	var inspectMod, statusMsg string
	otherSlots := otherBarSlots(slot)

	if lt.addSlotBtns[slot].Clicked(gtx) {
		lt.showPicker = true
		lt.pickerSlot = slot
		lt.pickerSearch.SetText("")
		lt.customNameEd.SetText("")
		lt.buildPickerItems(ws, barIdx)
	}

	for i := range mods {
		r := rows[i]
		if r.up.Clicked(gtx) && i > 0 {
			mods[i-1], mods[i] = mods[i], mods[i-1]
			_ = ws.SetBarModules(barIdx, slot, mods)
			break
		}
		if r.down.Clicked(gtx) && i < len(mods)-1 {
			mods[i+1], mods[i] = mods[i], mods[i+1]
			_ = ws.SetBarModules(barIdx, slot, mods)
			break
		}
		if r.moveA.Clicked(gtx) {
			target := otherSlots[0]
			m := mods[i]
			mods = append(mods[:i], mods[i+1:]...)
			_ = ws.SetBarModules(barIdx, slot, mods)
			tMods := append(ws.GetBarModules(barIdx, target), m)
			_ = ws.SetBarModules(barIdx, target, tMods)
			statusMsg = fmt.Sprintf("Moved %s to %s", m, target)
			break
		}
		if r.moveB.Clicked(gtx) {
			target := otherSlots[1]
			m := mods[i]
			mods = append(mods[:i], mods[i+1:]...)
			_ = ws.SetBarModules(barIdx, slot, mods)
			tMods := append(ws.GetBarModules(barIdx, target), m)
			_ = ws.SetBarModules(barIdx, target, tMods)
			statusMsg = fmt.Sprintf("Moved %s to %s", m, target)
			break
		}
		if r.edit.Clicked(gtx) {
			inspectMod = mods[i]
		}
		if r.remove.Clicked(gtx) {
			m := mods[i]
			mods = append(mods[:i], mods[i+1:]...)
			_ = ws.SetBarModules(barIdx, slot, mods)
			statusMsg = fmt.Sprintf("Removed %s from %s", m, slot)
			break
		}
	}

	mods = ws.GetBarModules(barIdx, slot)
	if len(lt.slotClicks[slot]) != len(mods) {
		rows = make([]*slotRowClicks, len(mods))
		for i := range rows {
			rows[i] = &slotRowClicks{}
		}
		lt.slotClicks[slot] = rows
	}

	dims := layout.Inset{Bottom: unit.Dp(sp12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return surfaceBox(gtx, pal.Bg, color.NRGBA{}, sp8, sp12, func(gtx layout.Context) layout.Dimensions {
			children := []layout.FlexChild{
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							lbl := material.Label(th, 14, slotTitle(slot))
							lbl.Color = pal.Text
							lbl.Font.Weight = font.SemiBold
							return lbl.Layout(gtx)
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return compactButton(gtx, th, lt.addSlotBtns[slot], "Add module", pal.Accent, pal.AccentFg, color.NRGBA{}, true)
						}),
					)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(sp8)}.Layout),
			}

			if len(mods) == 0 {
				children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					empty := material.Label(th, 12, "No modules assigned yet. Select Add module above.")
					empty.Color = pal.TextMuted
					return empty.Layout(gtx)
				}))
			}

			for idx, modName := range mods {
				mName := modName
				row := rows[idx]
				canUp := idx > 0
				canDown := idx < len(mods)-1
				children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: unit.Dp(sp4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return surfaceBox(gtx, pal.Surface, color.NRGBA{}, sp4, sp8, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								// Row 1: Module name + type tag + Edit / Remove
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
											return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
												layout.Rigid(func(gtx layout.Context) layout.Dimensions {
													lbl := material.Label(th, 14, mName)
													lbl.Color = pal.Text
													lbl.Font.Weight = font.Medium
													lbl.MaxLines = 1
													return lbl.Layout(gtx)
												}),
												layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
												layout.Rigid(func(gtx layout.Context) layout.Dimensions {
													if strings.HasPrefix(mName, "group/") {
														return smallBadge(gtx, th, "group", withAlpha(pal.Accent, 70), pal.Text)
													}
													if strings.HasPrefix(mName, "custom/") {
														return smallBadge(gtx, th, "custom", pal.SurfaceHigh, pal.TextMuted)
													}
													return layout.Dimensions{}
												}),
											)
										}),
										layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
												layout.Rigid(func(gtx layout.Context) layout.Dimensions {
													return layout.Inset{Right: unit.Dp(sp4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
														return compactButton(gtx, th, &row.edit, "Edit", pal.Accent, pal.AccentFg, color.NRGBA{}, true)
													})
												}),
												layout.Rigid(func(gtx layout.Context) layout.Dimensions {
													return compactButton(gtx, th, &row.remove, "Remove", pal.SurfaceHigh, pal.Danger, color.NRGBA{}, true)
												}),
											)
										}),
									)
								}),
								layout.Rigid(layout.Spacer{Height: unit.Dp(sp4)}.Layout),
								// Row 2: Order and move controls
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return layout.Inset{Right: unit.Dp(sp4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
												return compactButton(gtx, th, &row.up, "Up", pal.SurfaceHigh, pal.Text, color.NRGBA{}, canUp)
											})
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return layout.Inset{Right: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
												return compactButton(gtx, th, &row.down, "Down", pal.SurfaceHigh, pal.Text, color.NRGBA{}, canDown)
											})
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return layout.Inset{Right: unit.Dp(sp4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
												return compactButton(gtx, th, &row.moveA, "To "+shortSlot(otherSlots[0]), pal.SurfaceHigh, pal.TextMuted, color.NRGBA{}, true)
											})
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return compactButton(gtx, th, &row.moveB, "To "+shortSlot(otherSlots[1]), pal.SurfaceHigh, pal.TextMuted, color.NRGBA{}, true)
										}),
									)
								}),
							)
						})
					})
				}))
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
		})
	})

	return dims, inspectMod, statusMsg
}

func (lt *LayoutTab) buildPickerItems(ws *waybar.Workspace, barIdx int) {
	var items []*pickerItem
	seen := make(map[string]bool)

	for _, def := range ws.DefinedModules(barIdx) {
		seen[def.Name] = true
		spec := waybar.LookupModuleSpec(def.Name)
		items = append(items, &pickerItem{
			name:  def.Name,
			title: def.Name + " (" + def.File.RelName + ")",
			desc:  spec.Description,
			spec:  spec,
		})
	}
	for _, spec := range waybar.BuiltinModules {
		if strings.HasSuffix(spec.TypePrefix, "/") || seen[spec.TypePrefix] {
			continue
		}
		items = append(items, &pickerItem{
			name:  spec.TypePrefix,
			title: spec.Title + " (" + spec.TypePrefix + ")",
			desc:  spec.Description,
			isNew: true,
			spec:  spec,
		})
	}
	lt.pickerItems = items
}

func (lt *LayoutTab) layoutPickerPanel(gtx layout.Context, th *material.Theme, pal Palette, ws *waybar.Workspace, barIdx int) (layout.Dimensions, string) {
	if lt.pickerClose.Clicked(gtx) {
		lt.showPicker = false
		return layout.Dimensions{}, ""
	}
	if lt.customAddBtn.Clicked(gtx) {
		name := strings.TrimSpace(lt.customNameEd.Text())
		if name != "" {
			if !strings.Contains(name, "/") && !strings.Contains(name, "#") {
				name = "custom/" + name
			}
			spec := waybar.LookupModuleSpec(name)
			_ = ws.CreateModule(barIdx, name, spec.DefaultConfig, lt.pickerSlot)
			lt.showPicker = false
			return layout.Dimensions{}, fmt.Sprintf("Added %s to %s", name, lt.pickerSlot)
		}
	}

	q := strings.ToLower(strings.TrimSpace(lt.pickerSearch.Text()))
	var filtered []*pickerItem
	for _, it := range lt.pickerItems {
		if q == "" || strings.Contains(strings.ToLower(it.name+" "+it.title+" "+it.desc), q) {
			filtered = append(filtered, it)
		}
	}

	for _, it := range filtered {
		if it.click.Clicked(gtx) {
			if it.isNew {
				_ = ws.CreateModule(barIdx, it.name, it.spec.DefaultConfig, lt.pickerSlot)
			} else {
				cur := append(ws.GetBarModules(barIdx, lt.pickerSlot), it.name)
				_ = ws.SetBarModules(barIdx, lt.pickerSlot, cur)
			}
			lt.showPicker = false
			return layout.Dimensions{}, fmt.Sprintf("Added %s to %s", it.name, lt.pickerSlot)
		}
	}

	dims := surfaceBox(gtx, pal.Surface, color.NRGBA{}, sp12, sp16, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						h := material.Label(th, 18, "Add module to "+lt.pickerSlot)
						h.Color = pal.Text
						h.Font.Weight = font.SemiBold
						return h.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(sp12)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return pillButton(gtx, th, &lt.pickerClose, "Back to slots", pal.SurfaceHigh, pal.Text, color.NRGBA{})
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(sp12)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(0.55, func(gtx layout.Context) layout.Dimensions {
						return inputFieldBox(gtx, th, pal, &lt.pickerSearch, "Search modules (clock, network, custom/...)")
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(sp12)}.Layout),
					layout.Flexed(0.30, func(gtx layout.Context) layout.Dimensions {
						return inputFieldBox(gtx, th, pal, &lt.customNameEd, "custom/name or group/name")
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						canCreate := strings.TrimSpace(lt.customNameEd.Text()) != ""
						return compactButton(gtx, th, &lt.customAddBtn, "Create module", pal.Accent, pal.AccentFg, color.NRGBA{}, canCreate)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(sp12)}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return material.List(th, &lt.pickerList).Layout(gtx, len(filtered), func(gtx layout.Context, idx int) layout.Dimensions {
					it := filtered[idx]
					return layout.Inset{Bottom: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return surfaceBox(gtx, pal.Bg, color.NRGBA{}, sp8, sp12, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											t := material.Label(th, 14, it.title)
											t.Color = pal.Text
											t.Font.Weight = font.SemiBold
											return t.Layout(gtx)
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											d := material.Label(th, 12, it.desc)
											d.Color = pal.TextMuted
											return layout.Inset{Top: unit.Dp(sp2)}.Layout(gtx, d.Layout)
										}),
									)
								}),
								layout.Rigid(layout.Spacer{Width: unit.Dp(sp12)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									lbl := "Add to slot"
									if it.isNew {
										lbl = "Create and add"
									}
									return compactButton(gtx, th, &it.click, lbl, pal.Accent, pal.AccentFg, color.NRGBA{}, true)
								}),
							)
						})
					})
				})
			}),
		)
	})
	_ = jsonc.KindObject
	return dims, ""
}

func slotTitle(slot string) string {
	switch slot {
	case "modules-left":
		return "Left or top (modules-left)"
	case "modules-center":
		return "Center (modules-center)"
	case "modules-right":
		return "Right or bottom (modules-right)"
	default:
		return slot
	}
}

func otherBarSlots(slot string) [2]string {
	switch slot {
	case "modules-left":
		return [2]string{"modules-center", "modules-right"}
	case "modules-center":
		return [2]string{"modules-left", "modules-right"}
	default:
		return [2]string{"modules-left", "modules-center"}
	}
}

func shortSlot(slot string) string {
	switch slot {
	case "modules-left":
		return "left"
	case "modules-center":
		return "center"
	default:
		return "right"
	}
}
