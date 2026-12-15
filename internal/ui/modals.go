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

	"github.com/sanixmon/wcc/internal/waybar"
)

// DiffModal previews all file diffs before saving and reloading Waybar.
type DiffModal struct {
	Visible    bool
	diffs      []waybar.FileDiff
	scroll     widget.List
	cancelBtn  widget.Clickable
	confirmBtn widget.Clickable
}

func (m *DiffModal) Open(ws *waybar.Workspace) {
	m.diffs = ws.ComputeDiffs()
	m.scroll.Axis = layout.Vertical
	m.Visible = true
}

// Layout renders the diff modal. Returns (confirmed bool, closed bool).
func (m *DiffModal) Layout(gtx layout.Context, th *material.Theme, pal Palette) (bool, bool) {
	if !m.Visible {
		return false, false
	}
	if m.cancelBtn.Clicked(gtx) {
		m.Visible = false
		return false, true
	}
	if m.confirmBtn.Clicked(gtx) {
		m.Visible = false
		return true, false
	}

	type row struct {
		isHeader bool
		header   string
		line     waybar.DiffLine
	}
	var rows []row
	for _, d := range m.diffs {
		rows = append(rows, row{
			isHeader: true,
			header:   fmt.Sprintf("%s  (+%d / -%d)", d.RelName, d.Added, d.Removed),
		})
		for _, dl := range d.Lines {
			rows = append(rows, row{line: dl})
		}
	}

	layoutModalOverlay(gtx, pal, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						h := material.Label(th, 18, "Review changes before applying")
						h.Color = pal.Text
						h.Font.Weight = font.SemiBold
						return h.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(sp12)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						c := material.Label(th, 12, "Backup saved to ~/.local/state/wcc/backups/")
						c.Color = pal.TextMuted
						return c.Layout(gtx)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(sp12)}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return surfaceBox(gtx, pal.Bg, color.NRGBA{}, sp8, sp12, func(gtx layout.Context) layout.Dimensions {
					if len(rows) == 0 {
						l := material.Label(th, 14, "No pending file edits. Waybar will be reloaded directly.")
						l.Color = pal.TextMuted
						return l.Layout(gtx)
					}
					return material.List(th, &m.scroll).Layout(gtx, len(rows), func(gtx layout.Context, idx int) layout.Dimensions {
						r := rows[idx]
						if r.isHeader {
							return layout.Inset{Top: unit.Dp(sp8), Bottom: unit.Dp(sp4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								lbl := material.Label(th, 14, r.header)
								lbl.Color = pal.Text
								lbl.Font.Typeface = "Geist Mono"
								lbl.Font.Weight = font.SemiBold
								return lbl.Layout(gtx)
							})
						}
						col := pal.TextMuted
						prefix := "  "
						switch r.line.Kind {
						case '+':
							col = pal.Text
							prefix = "+ "
						case '-':
							col = pal.Danger
							prefix = "- "
						}
						lbl := material.Label(th, 12, prefix+r.line.Text)
						lbl.Color = col
						lbl.Font.Typeface = "Geist Mono"
						return lbl.Layout(gtx)
					})
				})
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(sp12)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceStart}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return pillButton(gtx, th, &m.cancelBtn, "Cancel", pal.SurfaceHigh, pal.Text, color.NRGBA{})
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return mainButton(gtx, th, &m.confirmBtn, "Save and reload Waybar", pal, true)
					}),
				)
			}),
		)
	})
	return false, false
}

// BackupsModal lists saved backups and lets the user restore any snapshot.
type BackupsModal struct {
	Visible  bool
	entries  []waybar.BackupEntry
	clicks   []widget.Clickable
	scroll   widget.List
	closeBtn widget.Clickable
}

func (m *BackupsModal) Open() {
	m.entries, _ = waybar.ListBackups()
	m.clicks = make([]widget.Clickable, len(m.entries))
	m.scroll.Axis = layout.Vertical
	m.Visible = true
}

// Layout renders the backups browser modal. Returns selected BackupEntry to restore if clicked.
func (m *BackupsModal) Layout(gtx layout.Context, th *material.Theme, pal Palette) *waybar.BackupEntry {
	if !m.Visible {
		return nil
	}
	if m.closeBtn.Clicked(gtx) {
		m.Visible = false
		return nil
	}
	for i := range m.entries {
		if m.clicks[i].Clicked(gtx) {
			chosen := m.entries[i]
			m.Visible = false
			return &chosen
		}
	}

	layoutModalOverlay(gtx, pal, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						h := material.Label(th, 18, "Saved configuration backups")
						h.Color = pal.Text
						h.Font.Weight = font.SemiBold
						return h.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(sp12)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return pillButton(gtx, th, &m.closeBtn, "Close", pal.SurfaceHigh, pal.Text, color.NRGBA{})
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(sp12)}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				if len(m.entries) == 0 {
					l := material.Label(th, 14, "No backups saved yet. A snapshot is created automatically whenever you apply changes.")
					l.Color = pal.TextMuted
					return l.Layout(gtx)
				}
				return material.List(th, &m.scroll).Layout(gtx, len(m.entries), func(gtx layout.Context, idx int) layout.Dimensions {
					be := m.entries[idx]
					return layout.Inset{Bottom: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return surfaceBox(gtx, pal.Bg, color.NRGBA{}, sp8, sp12, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											t := material.Label(th, 14, fmt.Sprintf("%s · %s", be.CreatedAt.Format("2006-01-02 15:04:05"), be.Reason))
											t.Color = pal.Text
											t.Font.Typeface = "Geist Mono"
											t.Font.Weight = font.Medium
											return t.Layout(gtx)
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											sub := material.Label(th, 12, fmt.Sprintf("%s (%s)", be.ConfigDir, strings.Join(be.Files, ", ")))
											sub.Color = pal.TextMuted
											return layout.Inset{Top: unit.Dp(sp2)}.Layout(gtx, sub.Layout)
										}),
									)
								}),
								layout.Rigid(layout.Spacer{Width: unit.Dp(sp12)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return compactButton(gtx, th, &m.clicks[idx], "Restore", pal.Accent, pal.AccentFg, color.NRGBA{}, true)
								}),
							)
						})
					})
				})
			}),
		)
	})
	return nil
}

func layoutModalOverlay(gtx layout.Context, pal Palette, body layout.Widget) layout.Dimensions {
	fillBackground(gtx, withAlpha(pal.Backdrop, 190))
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X-gtx.Dp(sp4*12), gtx.Dp(780))
		gtx.Constraints.Max.Y = min(gtx.Constraints.Max.Y-gtx.Dp(sp4*12), gtx.Dp(560))
		gtx.Constraints.Min.X = min(gtx.Constraints.Max.X, gtx.Dp(460))
		return surfaceBox(gtx, pal.Surface, pal.Border, sp12, sp16, body)
	})
}
