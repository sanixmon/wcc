package ui

import (
	"fmt"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/sanixmon/wcc/internal/css"
	"github.com/sanixmon/wcc/internal/jsonc"
	"github.com/sanixmon/wcc/internal/waybar"
)

type rawFileEntry struct {
	relName string
	path    string
	isJSONC bool
	source  string
}

// RawTab provides a raw JSONC/CSS code inspector and fallback editor with live validation.
type RawTab struct {
	selectedPath string
	fileClicks   map[string]*widget.Clickable
	editor       widget.Editor
	syncBtn      widget.Clickable
	revertBtn    widget.Clickable
	lastErr      string
	lastLoadedSrc string
	dirtyBuffer   bool
}

func NewRawTab() *RawTab {
	rt := &RawTab{
		fileClicks: make(map[string]*widget.Clickable),
	}
	rt.editor.SingleLine = false
	return rt
}

func (rt *RawTab) allFiles(ws *waybar.Workspace) []rawFileEntry {
	var files []rawFileEntry
	for _, cf := range ws.AllJSONC {
		files = append(files, rawFileEntry{
			relName: cf.RelName,
			path:    cf.Path,
			isJSONC: true,
			source:  cf.Doc.Source,
		})
	}
	for _, cf := range ws.AllCSS {
		files = append(files, rawFileEntry{
			relName: cf.RelName,
			path:    cf.Path,
			isJSONC: false,
			source:  cf.Sheet.Source,
		})
	}
	return files
}

// ForceReload loads the currently selected file's text from workspace into the editor buffer.
func (rt *RawTab) ForceReload(ws *waybar.Workspace) {
	files := rt.allFiles(ws)
	if len(files) == 0 {
		return
	}
	for _, f := range files {
		if f.path == rt.selectedPath {
			rt.lastLoadedSrc = f.source
			rt.editor.SetText(f.source)
			rt.dirtyBuffer = false
			rt.lastErr = ""
			return
		}
	}
	rt.selectedPath = files[0].path
	rt.lastLoadedSrc = files[0].source
	rt.editor.SetText(files[0].source)
	rt.dirtyBuffer = false
	rt.lastErr = ""
}

// Layout renders the Raw Code / Fallback Inspector tab.
func (rt *RawTab) Layout(gtx layout.Context, th *material.Theme, pal Palette, ws *waybar.Workspace) (bool, string) {
	files := rt.allFiles(ws)
	if len(files) == 0 {
		lbl := material.Label(th, 14, "No configuration files loaded.")
		lbl.Color = pal.TextMuted
		lbl.Layout(gtx)
		return false, ""
	}
	if rt.selectedPath == "" {
		rt.selectedPath = files[0].path
		rt.lastLoadedSrc = files[0].source
		rt.editor.SetText(files[0].source)
	}

	var cur rawFileEntry
	for _, f := range files {
		if f.path == rt.selectedPath {
			cur = f
			break
		}
	}

	var synced bool
	var statusMsg string

	for _, f := range files {
		clk, ok := rt.fileClicks[f.path]
		if !ok {
			clk = &widget.Clickable{}
			rt.fileClicks[f.path] = clk
		}
		if clk.Clicked(gtx) {
			rt.selectedPath = f.path
			rt.lastLoadedSrc = f.source
			rt.editor.SetText(f.source)
			rt.dirtyBuffer = false
			rt.lastErr = ""
			cur = f
		}
	}

	for {
		ev, ok := rt.editor.Update(gtx)
		if !ok {
			break
		}
		if _, isChange := ev.(widget.ChangeEvent); isChange {
			txt := rt.editor.Text()
			if txt == rt.lastLoadedSrc && !rt.dirtyBuffer {
				continue
			}
			rt.dirtyBuffer = txt != cur.source
			if cur.isJSONC {
				if _, err := jsonc.Parse(txt); err != nil {
					rt.lastErr = err.Error()
				} else {
					rt.lastErr = ""
				}
			} else {
				if _, err := css.Parse(txt); err != nil {
					rt.lastErr = err.Error()
				} else {
					rt.lastErr = ""
				}
			}
		}
	}

	if rt.revertBtn.Clicked(gtx) {
		rt.lastLoadedSrc = cur.source
		rt.editor.SetText(cur.source)
		rt.dirtyBuffer = false
		rt.lastErr = ""
		statusMsg = fmt.Sprintf("Reset buffer for %s", cur.relName)
	}
	if rt.syncBtn.Clicked(gtx) {
		if err := ws.UpdateRawFile(cur.path, rt.editor.Text()); err != nil {
			rt.lastErr = err.Error()
		} else {
			rt.lastLoadedSrc = rt.editor.Text()
			rt.dirtyBuffer = false
			rt.lastErr = ""
			synced = true
			statusMsg = fmt.Sprintf("Applied buffer to %s", cur.relName)
		}
	}

	canApply := rt.dirtyBuffer && rt.lastErr == ""

	surfaceBox(gtx, pal.Surface, color.NRGBA{}, sp12, sp12, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				var children []layout.FlexChild
				for _, f := range files {
					file := f
					clk := rt.fileClicks[file.path]
					bg, fg := pal.SurfaceHigh, pal.TextMuted
					if file.path == rt.selectedPath {
						bg, fg = pal.Accent, pal.AccentFg
					}
					children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Right: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return compactButton(gtx, th, clk, file.relName, bg, fg, color.NRGBA{}, true)
						})
					}))
				}
				children = append(children, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layout.Dimensions{}
				}))
				children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					badgeTxt := "Valid syntax"
					badgeBg := pal.SurfaceHigh
					badgeFg := pal.TextMuted
					if rt.lastErr != "" {
						badgeTxt = "Syntax error"
						badgeBg = withAlpha(pal.Danger, 60)
						badgeFg = pal.Danger
					} else if rt.dirtyBuffer {
						badgeTxt = "Unsynced buffer"
						badgeBg = withAlpha(pal.Accent, 60)
						badgeFg = pal.Text
					}
					return smallBadge(gtx, th, badgeTxt, badgeBg, badgeFg)
				}))
				children = append(children, layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout))
				children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return compactButton(gtx, th, &rt.revertBtn, "Reset buffer", pal.SurfaceHigh, pal.Text, color.NRGBA{}, rt.dirtyBuffer)
				}))
				children = append(children, layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout))
				children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return compactButton(gtx, th, &rt.syncBtn, "Apply buffer", pal.Accent, pal.AccentFg, color.NRGBA{}, canApply)
				}))
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if rt.lastErr == "" {
					return layout.Dimensions{}
				}
				return layout.Inset{Top: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					lbl := material.Label(th, 12, rt.lastErr)
					lbl.Color = pal.Danger
					lbl.Font.Typeface = "Geist Mono"
					return lbl.Layout(gtx)
				})
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(sp8)}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				border := pal.Border
				if rt.lastErr != "" {
					border = pal.Danger
				} else if gtx.Focused(&rt.editor) {
					border = pal.Accent
				}
				return surfaceBox(gtx, pal.Bg, border, sp8, sp12, func(gtx layout.Context) layout.Dimensions {
					me := material.Editor(th, &rt.editor, "")
					me.Color = pal.Text
					me.HintColor = pal.TextMuted
					me.TextSize = unit.Sp(14)
					me.Font.Typeface = "Geist Mono"
					me.Font.Weight = font.Normal
					return me.Layout(gtx)
				})
			}),
		)
	})
	return synced, statusMsg
}
