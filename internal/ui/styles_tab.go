package ui

import (
	"fmt"
	"image/color"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/sanixmon/wcc/internal/css"
	"github.com/sanixmon/wcc/internal/waybar"
)

// StylesTab provides visual editing for style.css rules and colors.css @define-color tokens.
type StylesTab struct {
	subMode       int // 0 = style.css rules, 1 = colors.css tokens
	modeRulesBtn  widget.Clickable
	modeColorsBtn widget.Clickable

	ruleSearch     widget.Editor
	ruleList       widget.List
	inspectorList  widget.List
	ruleClicks     []widget.Clickable
	selectedRule   int
	syncedRule     int
	propEds        map[string]*widget.Editor
	lastPropText   map[string]string
	propAlpha      map[string]*widget.Float
	propTokenPick  map[string]map[string]*widget.Clickable
	propShowTokens map[string]*widget.Clickable
	openTokenProp  string
	extraEds       map[string]*widget.Editor
	lastExtraText  map[string]string
	extraDels      map[string]*widget.Clickable
	newRuleSel     widget.Editor
	newRuleBtn     widget.Clickable
	newPropName    widget.Editor
	newPropVal     widget.Editor
	addPropBtn     widget.Clickable

	colorList     widget.List
	colorEds      map[string]*widget.Editor
	lastColorText map[string]string
	colorR     map[string]*widget.Float
	colorG     map[string]*widget.Float
	colorB     map[string]*widget.Float
	colorDel   map[string]*widget.Clickable
	newTokName widget.Editor
	newTokHex  widget.Editor
	addTokBtn  widget.Clickable
}

func NewStylesTab() *StylesTab {
	st := &StylesTab{
		syncedRule:     -1,
		propEds:        make(map[string]*widget.Editor),
		lastPropText:   make(map[string]string),
		propAlpha:      make(map[string]*widget.Float),
		propTokenPick:  make(map[string]map[string]*widget.Clickable),
		propShowTokens: make(map[string]*widget.Clickable),
		extraEds:       make(map[string]*widget.Editor),
		lastExtraText:  make(map[string]string),
		extraDels:      make(map[string]*widget.Clickable),
		colorEds:       make(map[string]*widget.Editor),
		lastColorText:  make(map[string]string),
		colorR:         make(map[string]*widget.Float),
		colorG:         make(map[string]*widget.Float),
		colorB:         make(map[string]*widget.Float),
		colorDel:       make(map[string]*widget.Clickable),
	}
	st.ruleList.Axis = layout.Vertical
	st.inspectorList.Axis = layout.Vertical
	st.colorList.Axis = layout.Vertical
	st.ruleSearch.SingleLine = true
	st.newRuleSel.SingleLine = true
	st.newPropName.SingleLine = true
	st.newPropVal.SingleLine = true
	st.newTokName.SingleLine = true
	st.newTokHex.SingleLine = true
	return st
}

func (st *StylesTab) ForceResync() {
	st.syncedRule = -1
}

func (st *StylesTab) syncRule(ws *waybar.Workspace) {
	if ws.MainCSS == nil || ws.MainCSS.Sheet == nil {
		return
	}
	rules := ws.MainCSS.Sheet.Rules
	if st.selectedRule < 0 || st.selectedRule >= len(rules) {
		st.selectedRule = 0
	}
	if st.syncedRule == st.selectedRule && len(st.propEds) > 0 {
		return
	}
	if len(rules) == 0 {
		return
	}
	st.syncedRule = st.selectedRule
	rule := rules[st.selectedRule]
	tokens := ws.TokenMap()

	st.propEds = make(map[string]*widget.Editor)
	st.lastPropText = make(map[string]string)
	st.propAlpha = make(map[string]*widget.Float)
	st.propShowTokens = make(map[string]*widget.Clickable)
	st.propTokenPick = make(map[string]map[string]*widget.Clickable)
	st.extraEds = make(map[string]*widget.Editor)
	st.lastExtraText = make(map[string]string)
	st.extraDels = make(map[string]*widget.Clickable)
	st.openTokenProp = ""

	curated := make(map[string]bool)
	for _, cp := range waybar.CuratedCSSProps {
		curated[cp.Property] = true
		ed := &widget.Editor{SingleLine: true}
		val := ""
		if d := rule.GetDeclaration(cp.Property); d != nil {
			val = d.Value
		}
		st.lastPropText[cp.Property] = val
		ed.SetText(val)
		st.propEds[cp.Property] = ed
		if cp.IsColor {
			sp := css.ResolveColor(val, tokens)
			a := float32(1.0)
			if sp.Valid {
				a = float32(sp.Alpha)
			}
			st.propAlpha[cp.Property] = &widget.Float{Value: a}
			st.propShowTokens[cp.Property] = &widget.Clickable{}
			tm := make(map[string]*widget.Clickable)
			for tokName := range tokens {
				tm[tokName] = &widget.Clickable{}
			}
			st.propTokenPick[cp.Property] = tm
		}
	}

	for _, d := range rule.Declarations {
		if curated[d.Property] {
			continue
		}
		ed := &widget.Editor{SingleLine: true}
		st.lastExtraText[d.Property] = d.Value
		ed.SetText(d.Value)
		st.extraEds[d.Property] = ed
		st.extraDels[d.Property] = &widget.Clickable{}
	}
}

func (st *StylesTab) syncColors(ws *waybar.Workspace) {
	sheet := st.targetColorSheet(ws)
	if sheet == nil {
		return
	}
	if len(st.colorEds) == len(sheet.DefineColors) && len(sheet.DefineColors) > 0 {
		match := true
		for _, dc := range sheet.DefineColors {
			if _, ok := st.colorEds[dc.Name]; !ok {
				match = false
				break
			}
		}
		if match {
			return
		}
	}
	tokens := ws.TokenMap()
	st.colorEds = make(map[string]*widget.Editor)
	st.lastColorText = make(map[string]string)
	st.colorR = make(map[string]*widget.Float)
	st.colorG = make(map[string]*widget.Float)
	st.colorB = make(map[string]*widget.Float)
	st.colorDel = make(map[string]*widget.Clickable)
	for _, dc := range sheet.DefineColors {
		ed := &widget.Editor{SingleLine: true}
		st.lastColorText[dc.Name] = dc.Value
		ed.SetText(dc.Value)
		st.colorEds[dc.Name] = ed
		sp := css.ResolveColor(dc.Value, tokens)
		st.colorR[dc.Name] = &widget.Float{Value: float32(sp.Resolved.R) / 255.0}
		st.colorG[dc.Name] = &widget.Float{Value: float32(sp.Resolved.G) / 255.0}
		st.colorB[dc.Name] = &widget.Float{Value: float32(sp.Resolved.B) / 255.0}
		st.colorDel[dc.Name] = &widget.Clickable{}
	}
}

func (st *StylesTab) targetColorSheet(ws *waybar.Workspace) *css.Stylesheet {
	for _, cf := range ws.ImportedCSS {
		if cf.Sheet != nil && len(cf.Sheet.DefineColors) > 0 {
			return cf.Sheet
		}
	}
	if len(ws.ImportedCSS) > 0 {
		return ws.ImportedCSS[0].Sheet
	}
	if ws.MainCSS != nil {
		return ws.MainCSS.Sheet
	}
	return nil
}

func (st *StylesTab) targetColorRelName(ws *waybar.Workspace) string {
	for _, cf := range ws.ImportedCSS {
		if cf.Sheet != nil && len(cf.Sheet.DefineColors) > 0 {
			return cf.RelName
		}
	}
	if len(ws.ImportedCSS) > 0 {
		return ws.ImportedCSS[0].RelName
	}
	if ws.MainCSS != nil {
		return ws.MainCSS.RelName
	}
	return "colors.css"
}

// Layout renders the Visual Style & Color Editor tab.
func (st *StylesTab) Layout(gtx layout.Context, th *material.Theme, pal Palette, ws *waybar.Workspace) string {
	if st.modeRulesBtn.Clicked(gtx) {
		st.subMode = 0
	}
	if st.modeColorsBtn.Clicked(gtx) {
		st.subMode = 1
	}

	var statusMsg string
	layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						bg, fg := pal.Surface, pal.TextMuted
						if st.subMode == 0 {
							bg, fg = pal.Accent, pal.AccentFg
						}
						return pillButton(gtx, th, &st.modeRulesBtn, "Style rules (style.css)", bg, fg, color.NRGBA{})
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						bg, fg := pal.Surface, pal.TextMuted
						if st.subMode == 1 {
							bg, fg = pal.Accent, pal.AccentFg
						}
						return pillButton(gtx, th, &st.modeColorsBtn, "Color tokens ("+st.targetColorRelName(ws)+")", bg, fg, color.NRGBA{})
					}),
				)
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			if st.subMode == 1 {
				statusMsg = st.layoutColorsView(gtx, th, pal, ws)
			} else {
				statusMsg = st.layoutRulesView(gtx, th, pal, ws)
			}
			return layout.Dimensions{Size: gtx.Constraints.Max}
		}),
	)
	return statusMsg
}

func (st *StylesTab) layoutRulesView(gtx layout.Context, th *material.Theme, pal Palette, ws *waybar.Workspace) string {
	if ws.MainCSS == nil || ws.MainCSS.Sheet == nil {
		lbl := material.Label(th, 14, "No style.css found in this Waybar directory.")
		lbl.Color = pal.TextMuted
		lbl.Layout(gtx)
		return ""
	}

	st.syncRule(ws)
	sheet := ws.MainCSS.Sheet
	rules := sheet.Rules
	tokens := ws.TokenMap()

	var statusMsg string
	if st.newRuleBtn.Clicked(gtx) {
		sel := strings.TrimSpace(st.newRuleSel.Text())
		if sel != "" {
			if err := sheet.AddRule(sel, [][2]string{{"color", "@on_surface"}}); err == nil {
				st.newRuleSel.SetText("")
				st.selectedRule = len(sheet.Rules) - 1
				st.ForceResync()
				statusMsg = fmt.Sprintf("Added CSS rule %s", sel)
				rules = sheet.Rules
			}
		}
	}

	if len(st.ruleClicks) != len(rules) {
		st.ruleClicks = make([]widget.Clickable, len(rules))
	}

	q := strings.ToLower(strings.TrimSpace(st.ruleSearch.Text()))
	var visibleIdxs []int
	for i, r := range rules {
		if q == "" || strings.Contains(strings.ToLower(r.Selector), q) {
			visibleIdxs = append(visibleIdxs, i)
		}
	}
	for _, rIdx := range visibleIdxs {
		if st.ruleClicks[rIdx].Clicked(gtx) {
			st.selectedRule = rIdx
			st.syncedRule = -1
			st.syncRule(ws)
		}
	}

	layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
		// Left sidebar: Selectors
		layout.Flexed(0.32, func(gtx layout.Context) layout.Dimensions {
			return surfaceBox(gtx, pal.Surface, color.NRGBA{}, sp12, sp12, func(gtx layout.Context) layout.Dimensions {
				canAddRule := strings.TrimSpace(st.newRuleSel.Text()) != ""
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return inputFieldBox(gtx, th, pal, &st.ruleSearch, "Filter selectors (#clock, #waybar...)")
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(sp8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return inputFieldBox(gtx, th, pal, &st.newRuleSel, "#custom-new:hover")
							}),
							layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return compactButton(gtx, th, &st.newRuleBtn, "Add rule", pal.Accent, pal.AccentFg, color.NRGBA{}, canAddRule)
							}),
						)
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(sp8)}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						if len(visibleIdxs) == 0 {
							empty := material.Label(th, 14, "No selectors match that filter.")
							empty.Color = pal.TextMuted
							return empty.Layout(gtx)
						}
						return material.List(th, &st.ruleList).Layout(gtx, len(visibleIdxs), func(gtx layout.Context, i int) layout.Dimensions {
							rIdx := visibleIdxs[i]
							r := rules[rIdx]
							bg, border := pal.Bg, color.NRGBA{}
							if rIdx == st.selectedRule {
								bg, border = pal.SurfaceHigh, pal.Accent
							}
							return layout.Inset{Bottom: unit.Dp(sp4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return st.ruleClicks[rIdx].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return surfaceBox(gtx, bg, border, sp4, sp8, func(gtx layout.Context) layout.Dimensions {
										lbl := material.Label(th, 14, r.Selector)
										lbl.Color = pal.Text
										lbl.Font.Typeface = "Geist Mono"
										lbl.Font.Weight = font.Medium
										lbl.MaxLines = 1
										return lbl.Layout(gtx)
									})
								})
							})
						})
					}),
				)
			})
		}),
		layout.Rigid(layout.Spacer{Width: unit.Dp(sp12)}.Layout),
		// Right: Rule property inspector
		layout.Flexed(0.68, func(gtx layout.Context) layout.Dimensions {
			return surfaceBox(gtx, pal.Surface, color.NRGBA{}, sp12, sp12, func(gtx layout.Context) layout.Dimensions {
				if st.selectedRule < 0 || st.selectedRule >= len(rules) {
					lbl := material.Label(th, 14, "Select a CSS rule from the list to inspect its styles.")
					lbl.Color = pal.TextMuted
					return lbl.Layout(gtx)
				}
				rule := rules[st.selectedRule]

				if st.addPropBtn.Clicked(gtx) {
					pName := strings.TrimSpace(st.newPropName.Text())
					pVal := strings.TrimSpace(st.newPropVal.Text())
					if pName != "" && pVal != "" {
						_ = sheet.SetDeclaration(st.selectedRule, pName, pVal)
						st.newPropName.SetText("")
						st.newPropVal.SetText("")
						st.ForceResync()
						statusMsg = fmt.Sprintf("Set %s { %s: %s }", rule.Selector, pName, pVal)
					}
				}

				var extraKeys []string
				for k := range st.extraEds {
					extraKeys = append(extraKeys, k)
				}
				sortStrings(extraKeys)
				total := len(waybar.CuratedCSSProps) + len(extraKeys) + 1

				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						h := material.Label(th, 18, rule.Selector)
						h.Color = pal.Text
						h.Font.Typeface = "Geist Mono"
						h.Font.Weight = font.SemiBold
						return h.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: unit.Dp(sp8), Bottom: unit.Dp(sp12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return hRule(gtx, pal.Border)
						})
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return material.List(th, &st.inspectorList).Layout(gtx, total, func(gtx layout.Context, idx int) layout.Dimensions {
							if idx < len(waybar.CuratedCSSProps) {
								return st.layoutCuratedCSSProp(gtx, th, pal, sheet, tokens, waybar.CuratedCSSProps[idx])
							}
							eIdx := idx - len(waybar.CuratedCSSProps)
							if eIdx < len(extraKeys) {
								return st.layoutExtraCSSProp(gtx, th, pal, sheet, extraKeys[eIdx])
							}
							return st.layoutAddCSSPropRow(gtx, th, pal)
						})
					}),
				)
			})
		}),
	)
	return statusMsg
}

func (st *StylesTab) layoutCuratedCSSProp(gtx layout.Context, th *material.Theme, pal Palette, sheet *css.Stylesheet, tokens map[string]string, cp waybar.CSSPropSpec) layout.Dimensions {
	ed := st.propEds[cp.Property]
	for {
		ev, ok := ed.Update(gtx)
		if !ok {
			break
		}
		if _, isChange := ev.(widget.ChangeEvent); isChange {
			txt := ed.Text()
			if txt == st.lastPropText[cp.Property] {
				continue
			}
			st.lastPropText[cp.Property] = txt
			val := strings.TrimSpace(txt)
			if val == "" {
				_ = sheet.DeleteDeclaration(st.selectedRule, cp.Property)
			} else {
				_ = sheet.SetDeclaration(st.selectedRule, cp.Property, val)
				if cp.IsColor {
					sp := css.ResolveColor(val, tokens)
					if sp.Valid && st.propAlpha[cp.Property] != nil {
						st.propAlpha[cp.Property].Value = float32(sp.Alpha)
					}
				}
			}
		}
	}

	return layout.Inset{Bottom: unit.Dp(sp12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						l := material.Label(th, 14, cp.Label)
						l.Color = pal.Text
						l.Font.Weight = font.Medium
						return l.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						k := material.Label(th, 12, cp.Property)
						k.Color = pal.TextMuted
						k.Font.Typeface = "Geist Mono"
						return k.Layout(gtx)
					}),
				)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				d := material.Label(th, 12, cp.Description)
				d.Color = pal.TextMuted
				return layout.Inset{Top: unit.Dp(sp2), Bottom: unit.Dp(sp4)}.Layout(gtx, d.Layout)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if !cp.IsColor {
					return inputFieldBox(gtx, th, pal, ed, cp.Placeholder)
				}
				sp := css.ResolveColor(ed.Text(), tokens)
				swatchColor := color.NRGBA{0, 0, 0, 0}
				if sp.Valid {
					swatchColor = sp.Resolved
				}

				showBtn := st.propShowTokens[cp.Property]
				if showBtn != nil && showBtn.Clicked(gtx) {
					if st.openTokenProp == cp.Property {
						st.openTokenProp = ""
					} else {
						st.openTokenProp = cp.Property
					}
				}

				alphaSlider := st.propAlpha[cp.Property]
				if alphaSlider != nil && alphaSlider.Update(gtx) {
					if sp.IsToken && sp.TokenName != "" {
						expr := css.FormatTokenExpr(sp.TokenName, float64(alphaSlider.Value))
						st.lastPropText[cp.Property] = expr
						ed.SetText(expr)
						_ = sheet.SetDeclaration(st.selectedRule, cp.Property, expr)
					} else if sp.Valid {
						c := sp.Resolved
						c.A = uint8(alphaSlider.Value * 255)
						expr := css.FormatHex(c)
						st.lastPropText[cp.Property] = expr
						ed.SetText(expr)
						_ = sheet.SetDeclaration(st.selectedRule, cp.Property, expr)
					}
				}

				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return swatchBox(gtx, pal, swatchColor, sp24)
							}),
							layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return inputFieldBox(gtx, th, pal, ed, cp.Placeholder)
							}),
							layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if showBtn == nil || len(tokens) == 0 {
									return layout.Dimensions{}
								}
								return compactButton(gtx, th, showBtn, "Tokens", pal.SurfaceHigh, pal.Text, color.NRGBA{}, true)
							}),
						)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if alphaSlider == nil {
							return layout.Dimensions{}
						}
						return layout.Inset{Top: unit.Dp(sp4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									lbl := material.Label(th, 12, fmt.Sprintf("Alpha %.2f", alphaSlider.Value))
									lbl.Color = pal.TextMuted
									lbl.Font.Typeface = "Geist Mono"
									return lbl.Layout(gtx)
								}),
								layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									sl := material.Slider(th, alphaSlider)
									sl.Color = pal.Accent
									return sl.Layout(gtx)
								}),
							)
						})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if st.openTokenProp != cp.Property {
							return layout.Dimensions{}
						}
						return st.layoutTokenPickerGrid(gtx, th, pal, sheet, tokens, cp.Property, ed, alphaSlider)
					}),
				)
			}),
		)
	})
}

func (st *StylesTab) layoutTokenPickerGrid(gtx layout.Context, th *material.Theme, pal Palette, sheet *css.Stylesheet, tokens map[string]string, prop string, ed *widget.Editor, alphaSlider *widget.Float) layout.Dimensions {
	var names []string
	for k := range tokens {
		names = append(names, k)
	}
	sortStrings(names)

	clicks := st.propTokenPick[prop]
	for _, name := range names {
		if clk, ok := clicks[name]; ok && clk.Clicked(gtx) {
			a := float64(1.0)
			if alphaSlider != nil {
				a = float64(alphaSlider.Value)
			}
			expr := css.FormatTokenExpr(name, a)
			st.lastPropText[prop] = expr
			ed.SetText(expr)
			_ = sheet.SetDeclaration(st.selectedRule, prop, expr)
			st.openTokenProp = ""
		}
	}

	return layout.Inset{Top: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return surfaceBox(gtx, pal.Bg, color.NRGBA{}, sp8, sp8, func(gtx layout.Context) layout.Dimensions {
			var rows []layout.FlexChild
			const perRow = 3
			for i := 0; i < len(names); i += perRow {
				end := min(len(names), i+perRow)
				chunk := names[i:end]
				rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					var cols []layout.FlexChild
					for _, n := range chunk {
						tokName := n
						sp := css.ResolveColor("@"+tokName, tokens)
						clk := clicks[tokName]
						cols = append(cols, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Right: unit.Dp(sp4), Bottom: unit.Dp(sp4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return clk.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									bg := pal.SurfaceHigh
									if clk.Hovered() {
										bg = lighten(bg, 10)
									}
									return surfaceBox(gtx, bg, color.NRGBA{}, sp4, sp4, func(gtx layout.Context) layout.Dimensions {
										return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												return swatchBox(gtx, pal, sp.Resolved, sp16)
											}),
											layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
											layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
												l := material.Label(th, 12, "@"+tokName)
												l.Color = pal.Text
												l.Font.Typeface = "Geist Mono"
												l.MaxLines = 1
												return l.Layout(gtx)
											}),
										)
									})
								})
							})
						}))
					}
					return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, cols...)
				}))
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
		})
	})
}

func (st *StylesTab) layoutExtraCSSProp(gtx layout.Context, th *material.Theme, pal Palette, sheet *css.Stylesheet, prop string) layout.Dimensions {
	ed := st.extraEds[prop]
	delBtn := st.extraDels[prop]
	if delBtn.Clicked(gtx) {
		_ = sheet.DeleteDeclaration(st.selectedRule, prop)
		st.ForceResync()
		return layout.Dimensions{}
	}
	for {
		ev, ok := ed.Update(gtx)
		if !ok {
			break
		}
		if _, isChange := ev.(widget.ChangeEvent); isChange {
			txt := ed.Text()
			if txt == st.lastExtraText[prop] {
				continue
			}
			st.lastExtraText[prop] = txt
			v := strings.TrimSpace(txt)
			if v == "" {
				_ = sheet.DeleteDeclaration(st.selectedRule, prop)
			} else {
				_ = sheet.SetDeclaration(st.selectedRule, prop, v)
			}
		}
	}

	return layout.Inset{Bottom: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						l := material.Label(th, 14, prop)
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
				return inputFieldBox(gtx, th, pal, ed, "CSS value")
			}),
		)
	})
}

func (st *StylesTab) layoutAddCSSPropRow(gtx layout.Context, th *material.Theme, pal Palette) layout.Dimensions {
	canAdd := strings.TrimSpace(st.newPropName.Text()) != "" && strings.TrimSpace(st.newPropVal.Text()) != ""
	return layout.Inset{Top: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return surfaceBox(gtx, pal.Bg, color.NRGBA{}, sp8, sp12, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					l := material.Label(th, 14, "Add CSS declaration")
					l.Color = pal.Text
					l.Font.Weight = font.SemiBold
					return l.Layout(gtx)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(sp8)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(0.4, func(gtx layout.Context) layout.Dimensions {
							return inputFieldBox(gtx, th, pal, &st.newPropName, "property (e.g. border-left)")
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
						layout.Flexed(0.45, func(gtx layout.Context) layout.Dimensions {
							return inputFieldBox(gtx, th, pal, &st.newPropVal, "value (e.g. 2px solid @primary)")
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return compactButton(gtx, th, &st.addPropBtn, "Add", pal.Accent, pal.AccentFg, color.NRGBA{}, canAdd)
						}),
					)
				}),
			)
		})
	})
}

func (st *StylesTab) layoutColorsView(gtx layout.Context, th *material.Theme, pal Palette, ws *waybar.Workspace) string {
	sheet := st.targetColorSheet(ws)
	if sheet == nil {
		lbl := material.Label(th, 14, "No CSS file loaded.")
		lbl.Color = pal.TextMuted
		lbl.Layout(gtx)
		return ""
	}
	st.syncColors(ws)
	tokens := ws.TokenMap()

	var statusMsg string
	if st.addTokBtn.Clicked(gtx) {
		name := strings.TrimSpace(st.newTokName.Text())
		val := strings.TrimSpace(st.newTokHex.Text())
		if name != "" && val != "" {
			_ = sheet.SetDefineColor(name, val)
			st.newTokName.SetText("")
			st.newTokHex.SetText("")
			st.colorEds = make(map[string]*widget.Editor)
			st.syncColors(ws)
			statusMsg = fmt.Sprintf("Added @%s = %s", name, val)
		}
	}

	canAddTok := strings.TrimSpace(st.newTokName.Text()) != "" && strings.TrimSpace(st.newTokHex.Text()) != ""
	surfaceBox(gtx, pal.Surface, color.NRGBA{}, sp12, sp12, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(0.35, func(gtx layout.Context) layout.Dimensions {
						return inputFieldBox(gtx, th, pal, &st.newTokName, "token_name (e.g. accent)")
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
					layout.Flexed(0.45, func(gtx layout.Context) layout.Dimensions {
						return inputFieldBox(gtx, th, pal, &st.newTokHex, "#E5E5E5")
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return compactButton(gtx, th, &st.addTokBtn, "Add token", pal.Accent, pal.AccentFg, color.NRGBA{}, canAddTok)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(sp12)}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				dcs := sheet.DefineColors
				if len(dcs) == 0 {
					empty := material.Label(th, 14, "No @define-color tokens defined yet. Add one above.")
					empty.Color = pal.TextMuted
					return empty.Layout(gtx)
				}
				return material.List(th, &st.colorList).Layout(gtx, len(dcs), func(gtx layout.Context, idx int) layout.Dimensions {
					dc := dcs[idx]
					ed := st.colorEds[dc.Name]
					rSl := st.colorR[dc.Name]
					gSl := st.colorG[dc.Name]
					bSl := st.colorB[dc.Name]
					delBtn := st.colorDel[dc.Name]

					if delBtn != nil && delBtn.Clicked(gtx) {
						_ = sheet.DeleteDefineColor(dc.Name)
						st.colorEds = make(map[string]*widget.Editor)
						st.syncColors(ws)
						return layout.Dimensions{}
					}

					if ed != nil {
						for {
							ev, ok := ed.Update(gtx)
							if !ok {
								break
							}
							if _, isChange := ev.(widget.ChangeEvent); isChange {
								txt := ed.Text()
								if txt == st.lastColorText[dc.Name] {
									continue
								}
								st.lastColorText[dc.Name] = txt
								v := strings.TrimSpace(txt)
								if v != "" {
									_ = sheet.SetDefineColor(dc.Name, v)
									sp := css.ResolveColor(v, ws.TokenMap())
									if sp.Valid {
										rSl.Value = float32(sp.Resolved.R) / 255.0
										gSl.Value = float32(sp.Resolved.G) / 255.0
										bSl.Value = float32(sp.Resolved.B) / 255.0
									}
								}
							}
						}
					}

					if rSl != nil && gSl != nil && bSl != nil {
						changed := rSl.Update(gtx)
						changed = gSl.Update(gtx) || changed
						changed = bSl.Update(gtx) || changed
						if changed {
							c := color.NRGBA{
								R: uint8(rSl.Value * 255),
								G: uint8(gSl.Value * 255),
								B: uint8(bSl.Value * 255),
								A: 255,
							}
							h := css.FormatHex(c)
							st.lastColorText[dc.Name] = h
							ed.SetText(h)
							_ = sheet.SetDefineColor(dc.Name, h)
						}
					}

					sp := css.ResolveColor(dc.Value, tokens)
					return layout.Inset{Bottom: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return surfaceBox(gtx, pal.Bg, color.NRGBA{}, sp8, sp12, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return swatchBox(gtx, pal, sp.Resolved, sp24)
										}),
										layout.Rigid(layout.Spacer{Width: unit.Dp(sp12)}.Layout),
										layout.Flexed(0.35, func(gtx layout.Context) layout.Dimensions {
											lbl := material.Label(th, 14, "@"+dc.Name)
											lbl.Color = pal.Text
											lbl.Font.Typeface = "Geist Mono"
											lbl.Font.Weight = font.Medium
											return lbl.Layout(gtx)
										}),
										layout.Flexed(0.45, func(gtx layout.Context) layout.Dimensions {
											return inputFieldBox(gtx, th, pal, ed, "#RRGGBB")
										}),
										layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return compactButton(gtx, th, delBtn, "Delete", pal.SurfaceHigh, pal.Danger, color.NRGBA{}, true)
										}),
									)
								}),
								layout.Rigid(layout.Spacer{Height: unit.Dp(sp8)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											l := material.Label(th, 12, "R")
											l.Color = pal.TextMuted
											l.Font.Typeface = "Geist Mono"
											return l.Layout(gtx)
										}),
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
											sl := material.Slider(th, rSl)
											sl.Color = pal.Accent
											return sl.Layout(gtx)
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											l := material.Label(th, 12, "G")
											l.Color = pal.TextMuted
											l.Font.Typeface = "Geist Mono"
											return l.Layout(gtx)
										}),
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
											sl := material.Slider(th, gSl)
											sl.Color = pal.Accent
											return sl.Layout(gtx)
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											l := material.Label(th, 12, "B")
											l.Color = pal.TextMuted
											l.Font.Typeface = "Geist Mono"
											return l.Layout(gtx)
										}),
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
											sl := material.Slider(th, bSl)
											sl.Color = pal.Accent
											return sl.Layout(gtx)
										}),
									)
								}),
							)
						})
					})
				})
			}),
		)
	})
	return statusMsg
}
