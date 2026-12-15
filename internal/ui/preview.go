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

type previewChip struct {
	name  string
	slot  string
	click widget.Clickable
}

// PreviewStrip renders an interactive visual mockup of the active Waybar layout and colors.
type PreviewStrip struct {
	chips  []*previewChip
	scroll widget.List
}

func (p *PreviewStrip) syncModules(ws *waybar.Workspace, barIdx int) {
	var wanted []struct{ slot, name string }
	for _, slot := range []string{"modules-left", "modules-center", "modules-right"} {
		for _, m := range ws.GetBarModules(barIdx, slot) {
			wanted = append(wanted, struct{ slot, name string }{slot, m})
		}
	}
	if len(wanted) == len(p.chips) {
		same := true
		for i := range wanted {
			if p.chips[i].name != wanted[i].name || p.chips[i].slot != wanted[i].slot {
				same = false
				break
			}
		}
		if same {
			return
		}
	}
	p.chips = make([]*previewChip, len(wanted))
	for i, w := range wanted {
		p.chips[i] = &previewChip{name: w.name, slot: w.slot}
	}
}

// Layout draws the preview strip and returns its Dimensions plus the clicked module name (if any).
func (p *PreviewStrip) Layout(gtx layout.Context, th *material.Theme, pal Palette, ws *waybar.Workspace, barIdx int) (layout.Dimensions, string) {
	p.syncModules(ws, barIdx)
	p.scroll.Axis = layout.Horizontal

	pos := "top"
	if n := ws.GetBarProp(barIdx, "position"); n != nil {
		if s, ok := n.AsString(); ok && s != "" {
			pos = s
		}
	}

	barBg := pal.SurfaceHigh
	barFg := pal.Text
	barBorder := pal.Border
	tokens := ws.TokenMap()
	if ws.MainCSS != nil && ws.MainCSS.Sheet != nil {
		for _, r := range ws.MainCSS.Sheet.Rules {
			if strings.Contains(r.Selector, "window#waybar") {
				if d := r.GetDeclaration("background"); d != nil {
					if sp := css.ResolveColor(d.Value, tokens); sp.Valid {
						barBg = sp.Resolved
					}
				} else if d := r.GetDeclaration("background-color"); d != nil {
					if sp := css.ResolveColor(d.Value, tokens); sp.Valid {
						barBg = sp.Resolved
					}
				}
				if d := r.GetDeclaration("color"); d != nil {
					if sp := css.ResolveColor(d.Value, tokens); sp.Valid {
						barFg = sp.Resolved
					}
				}
			}
		}
	}
	if c, ok := tokens["primary"]; ok {
		if sp := css.ResolveColor(c, tokens); sp.Valid {
			barBorder = capSaturation(sp.Resolved, 0.75)
		}
	}

	var clickedModule string
	for _, ch := range p.chips {
		if ch.click.Clicked(gtx) {
			clickedModule = ch.name
		}
	}

	dims := surfaceBox(gtx, pal.Surface, color.NRGBA{}, sp8, sp12, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						lbl := material.Label(th, 14, "Waybar preview")
						lbl.Color = pal.Text
						lbl.Font.Weight = font.Medium
						return lbl.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(sp12)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						hint := material.Label(th, 12, fmt.Sprintf("%s edge · select any module to inspect", pos))
						hint.Color = pal.TextMuted
						return hint.Layout(gtx)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(sp8)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return surfaceBox(gtx, pal.Backdrop, barBorder, sp8, sp4, func(gtx layout.Context) layout.Dimensions {
					return surfaceBox(gtx, barBg, color.NRGBA{}, nestedRadius(sp8, sp4), sp4, func(gtx layout.Context) layout.Dimensions {
						// Render slots horizontally; allow horizontal scroll when narrow.
						type groupItem struct {
							isDivider bool
							chip      *previewChip
						}
						var items []groupItem
						addSlot := func(slot string) {
							var slotChips []*previewChip
							for _, ch := range p.chips {
								if ch.slot == slot {
									slotChips = append(slotChips, ch)
								}
							}
							if len(slotChips) == 0 {
								return
							}
							if len(items) > 0 {
								items = append(items, groupItem{isDivider: true})
							}
							for _, ch := range slotChips {
								items = append(items, groupItem{chip: ch})
							}
						}
						addSlot("modules-left")
						addSlot("modules-center")
						addSlot("modules-right")

						if len(items) == 0 {
							empty := material.Label(th, 12, "No modules placed on this bar yet.")
							empty.Color = pal.TextMuted
							return empty.Layout(gtx)
						}
						return material.List(th, &p.scroll).Layout(gtx, len(items), func(gtx layout.Context, idx int) layout.Dimensions {
							it := items[idx]
							if it.isDivider {
								return layout.Inset{Left: unit.Dp(sp8), Right: unit.Dp(sp12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									lbl := material.Label(th, 12, "|")
									lbl.Color = withAlpha(barFg, 90)
									return lbl.Layout(gtx)
								})
							}
							chip := it.chip
							bg := withAlpha(pal.SurfaceHigh, 220)
							if strings.HasPrefix(chip.name, "group/") {
								bg = withAlpha(pal.Accent, 75)
							}
							return layout.Inset{Right: unit.Dp(sp4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return compactButton(gtx, th, &chip.click, shortModuleLabel(chip.name), bg, fgColor(barFg), color.NRGBA{}, true)
							})
						})
					})
				})
			}),
		)
	})
	return dims, clickedModule
}

func fgColor(c color.NRGBA) color.NRGBA {
	if c.A == 0 {
		return color.NRGBA{R: 244, G: 244, B: 244, A: 255}
	}
	c.A = 255
	return c
}

func shortModuleLabel(name string) string {
	name = strings.TrimPrefix(name, "custom/")
	name = strings.TrimPrefix(name, "group/")
	return name
}
