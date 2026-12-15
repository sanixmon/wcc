package ui

import (
	"fmt"
	"image/color"
	"strings"

	"gioui.org/app"
	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/sanixmon/wcc/internal/waybar"
)

const (
	tabLayout = iota
	tabModules
	tabStyles
	tabRaw
)

// App holds the full Waybar Control Center UI state.
type App struct {
	ws         *waybar.Workspace
	barIdx     int
	activeTab  int
	syncTheme  bool
	palette    Palette
	theme      *material.Theme
	statusMsg  string
	statusErr  bool
	lastBackup *waybar.BackupEntry

	// Header & Nav widgets
	tabBtns      [4]widget.Clickable
	dirBtn       widget.Clickable
	editingDir   bool
	dirEd        widget.Editor
	dirLoadBtn   widget.Clickable
	dirCancelBtn widget.Clickable

	syncThemeBtn widget.Clickable
	backupsBtn   widget.Clickable
	discardBtn   widget.Clickable
	applyBtn     widget.Clickable
	quickRevert  widget.Clickable

	preview    PreviewStrip
	layoutTab  *LayoutTab
	modulesTab *ModulesTab
	stylesTab  *StylesTab
	rawTab     *RawTab

	diffModal    DiffModal
	backupsModal BackupsModal
}

// NewApp initializes the UI state for a loaded Waybar workspace.
func NewApp(ws *waybar.Workspace) *App {
	pal := DefaultDarkPalette(ws)
	a := &App{
		ws:         ws,
		syncTheme:  true,
		palette:    pal,
		theme:      NewGioTheme(pal),
		layoutTab:  NewLayoutTab(),
		modulesTab: NewModulesTab(),
		stylesTab:  NewStylesTab(),
		rawTab:     NewRawTab(),
		statusMsg:  fmt.Sprintf("Loaded %s", shortenHome(ws.Dir)),
	}
	a.dirEd.SingleLine = true
	a.dirEd.Submit = true
	return a
}

func (a *App) refreshTheme() {
	if a.syncTheme {
		a.palette = SyncPaletteFromCSS(a.ws)
	} else {
		a.palette = DefaultDarkPalette(nil)
	}
	a.theme = NewGioTheme(a.palette)
}

// Run runs the Gio window event loop until closed or signaled on quitCh.
func (a *App) Run(win *app.Window, quitCh <-chan struct{}) error {
	closedCh := make(chan struct{})
	defer close(closedCh)

	go func() {
		select {
		case <-quitCh:
			win.Perform(system.ActionClose)
			win.Invalidate()
		case <-closedCh:
		}
	}()

	var ops op.Ops
	for {
		select {
		case <-quitCh:
			win.Perform(system.ActionClose)
			return nil
		default:
		}
		switch ev := win.Event().(type) {
		case app.DestroyEvent:
			return ev.Err
		case app.FrameEvent:
			select {
			case <-quitCh:
				win.Perform(system.ActionClose)
				return nil
			default:
			}
			gtx := app.NewContext(&ops, ev)
			if a.handleGlobalKeys(gtx) {
				win.Perform(system.ActionClose)
			}
			a.layout(gtx)
			ev.Frame(gtx.Ops)
		}
	}
}

func (a *App) handleGlobalKeys(gtx layout.Context) bool {
	for {
		ev, ok := gtx.Event(key.Filter{Name: key.NameEscape})
		if !ok {
			break
		}
		if ke, ok := ev.(key.Event); ok && ke.State == key.Press && ke.Name == key.NameEscape {
			if a.diffModal.Visible {
				a.diffModal.Visible = false
				continue
			}
			if a.backupsModal.Visible {
				a.backupsModal.Visible = false
				continue
			}
			if a.editingDir {
				a.editingDir = false
				continue
			}
			if a.layoutTab.showPicker {
				a.layoutTab.showPicker = false
				continue
			}
			return true
		}
	}
	return false
}

func (a *App) reloadWorkspaceFromDisk(dir string) {
	ws, err := waybar.LoadWorkspace(dir)
	if err != nil {
		a.statusMsg = err.Error()
		a.statusErr = true
		return
	}
	a.ws = ws
	a.barIdx = 0
	a.refreshTheme()
	a.layoutTab.ForceSync(a.ws, a.barIdx)
	a.modulesTab.ForceResync(a.ws, a.barIdx)
	a.stylesTab.ForceResync()
	a.rawTab.ForceReload(a.ws)
}

func (a *App) switchConfigDir(raw string) {
	resolved, err := waybar.DiscoverConfigDir(strings.TrimSpace(raw))
	if err != nil {
		a.statusMsg = err.Error()
		a.statusErr = true
		return
	}
	a.statusErr = false
	a.reloadWorkspaceFromDisk(resolved)
	if !a.statusErr {
		a.statusMsg = "Loaded " + shortenHome(resolved)
	}
}

func (a *App) layout(gtx layout.Context) {
	event.Op(gtx.Ops, a)

	if a.dirBtn.Clicked(gtx) {
		a.editingDir = !a.editingDir
		if a.editingDir {
			a.dirEd.SetText(a.ws.Dir)
		}
	}
	if a.dirCancelBtn.Clicked(gtx) {
		a.editingDir = false
	}
	if a.dirLoadBtn.Clicked(gtx) {
		a.editingDir = false
		a.switchConfigDir(a.dirEd.Text())
	}
	for {
		ev, ok := a.dirEd.Update(gtx)
		if !ok {
			break
		}
		if _, isSub := ev.(widget.SubmitEvent); isSub {
			a.editingDir = false
			a.switchConfigDir(a.dirEd.Text())
		}
	}

	if a.syncThemeBtn.Clicked(gtx) {
		a.syncTheme = !a.syncTheme
		a.refreshTheme()
	}
	if a.backupsBtn.Clicked(gtx) {
		a.backupsModal.Open()
	}
	if a.discardBtn.Clicked(gtx) {
		if err := a.ws.DiscardChanges(); err != nil {
			a.statusMsg = err.Error()
			a.statusErr = true
		} else {
			a.layoutTab.ForceSync(a.ws, a.barIdx)
			a.modulesTab.ForceResync(a.ws, a.barIdx)
			a.stylesTab.ForceResync()
			a.rawTab.ForceReload(a.ws)
			a.statusMsg = "Discarded unsaved edits"
			a.statusErr = false
		}
	}
	if a.applyBtn.Clicked(gtx) {
		a.diffModal.Open(a.ws)
	}
	if a.quickRevert.Clicked(gtx) && a.lastBackup != nil {
		if err := waybar.RestoreBackup(a.lastBackup); err != nil {
			a.statusMsg = "Revert failed: " + err.Error()
			a.statusErr = true
		} else {
			a.reloadWorkspaceFromDisk(a.ws.Dir)
			_, alive, errLog := waybar.ReloadWaybar(a.ws, true)
			if alive {
				a.statusMsg = "Reverted to backup " + a.lastBackup.ID
				a.statusErr = false
			} else {
				a.statusMsg = "Restored backup; Waybar reported: " + firstLine(errLog)
				a.statusErr = errLog != ""
			}
			a.lastBackup = nil
		}
	}

	tabNames := [4]string{"Layout", "Modules", "Styles and colors", "Raw config"}
	for i := range a.tabBtns {
		if a.tabBtns[i].Clicked(gtx) {
			a.activeTab = i
			if i == tabLayout {
				a.layoutTab.ForceSync(a.ws, a.barIdx)
			} else if i == tabModules {
				a.modulesTab.ForceResync(a.ws, a.barIdx)
			} else if i == tabStyles {
				a.stylesTab.ForceResync()
			} else if i == tabRaw {
				a.rawTab.ForceReload(a.ws)
			}
		}
	}

	fillBackground(gtx, a.palette.Bg)

	layout.UniformInset(unit.Dp(sp12)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			// Header Bar (flat surface #1F1F1F, 12dp radius, 8dp padding -> 4dp inner buttons)
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return surfaceBox(gtx, a.palette.Surface, color.NRGBA{}, sp12, sp8, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											t := material.Label(a.theme, 20, "Waybar control center")
											t.Color = a.palette.Text
											t.Font.Weight = font.SemiBold
											return t.Layout(gtx)
										}),
										layout.Rigid(layout.Spacer{Width: unit.Dp(sp12)}.Layout),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return pillButton(gtx, a.theme, &a.dirBtn, shortenHome(a.ws.Dir), a.palette.SurfaceHigh, a.palette.TextMuted, color.NRGBA{})
										}),
									)
								}),
								layout.Rigid(layout.Spacer{Width: unit.Dp(sp12)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									dirty := a.ws.HasChanges()
									applyLbl := "Reload Waybar"
									if dirty {
										diffs := a.ws.ComputeDiffs()
										applyLbl = fmt.Sprintf("Apply (%d)", len(diffs))
									}
									syncLbl := "Theme: neutral"
									if a.syncTheme {
										syncLbl = "Theme: wallust"
									}
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return layout.Inset{Right: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
												return pillButton(gtx, a.theme, &a.syncThemeBtn, syncLbl, a.palette.SurfaceHigh, a.palette.TextMuted, color.NRGBA{})
											})
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return layout.Inset{Right: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
												return pillButton(gtx, a.theme, &a.backupsBtn, "Backups", a.palette.SurfaceHigh, a.palette.Text, color.NRGBA{})
											})
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											if !dirty {
												return layout.Dimensions{}
											}
											return layout.Inset{Right: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
												return pillButton(gtx, a.theme, &a.discardBtn, "Discard", a.palette.SurfaceHigh, a.palette.Danger, color.NRGBA{})
											})
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											if dirty {
												return mainButton(gtx, a.theme, &a.applyBtn, applyLbl, a.palette, true)
											}
											return pillButton(gtx, a.theme, &a.applyBtn, applyLbl, a.palette.SurfaceHigh, a.palette.Text, a.palette.Border)
										}),
									)
								}),
							)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if !a.editingDir {
								return layout.Dimensions{}
							}
							return layout.Inset{Top: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
									layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
										return inputFieldBox(gtx, a.theme, a.palette, &a.dirEd, "~/.config/waybar")
									}),
									layout.Rigid(layout.Spacer{Width: unit.Dp(sp8)}.Layout),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return pillButton(gtx, a.theme, &a.dirLoadBtn, "Load folder", a.palette.Accent, a.palette.AccentFg, color.NRGBA{})
									}),
									layout.Rigid(layout.Spacer{Width: unit.Dp(sp4)}.Layout),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return pillButton(gtx, a.theme, &a.dirCancelBtn, "Cancel", a.palette.SurfaceHigh, a.palette.TextMuted, color.NRGBA{})
									}),
								)
							})
						}),
					)
				})
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(sp8)}.Layout),
			// Mockup Waybar Preview Strip
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				dims, clicked := a.preview.Layout(gtx, a.theme, a.palette, a.ws, a.barIdx)
				if clicked != "" {
					a.activeTab = tabModules
					a.modulesTab.SelectModule(a.ws, a.barIdx, clicked)
				}
				return dims
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(sp8)}.Layout),
			// Navigation Tabs + Status
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						var children []layout.FlexChild
						for i, label := range tabNames {
							idx := i
							bg, fg := a.palette.Surface, a.palette.TextMuted
							border := color.NRGBA{}
							if a.activeTab == idx {
								bg, fg = a.palette.Accent, a.palette.AccentFg
							}
							children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Right: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return pillButton(gtx, a.theme, &a.tabBtns[idx], label, bg, fg, border)
								})
							}))
						}
						return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, children...)
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Left: unit.Dp(sp12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceStart}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									if a.lastBackup == nil {
										return layout.Dimensions{}
									}
									return layout.Inset{Right: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										return compactButton(gtx, a.theme, &a.quickRevert, "Revert last apply", a.palette.SurfaceHigh, a.palette.Text, a.palette.Accent, true)
									})
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									col := a.palette.TextMuted
									if a.statusErr {
										col = a.palette.Danger
									}
									lbl := material.Label(a.theme, 12, a.statusMsg)
									lbl.Color = col
									lbl.MaxLines = 1
									return lbl.Layout(gtx)
								}),
							)
						})
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(sp8)}.Layout),
			// Main Content Body
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				switch a.activeTab {
				case tabLayout:
					newBar, inspectMod, msg := a.layoutTab.Layout(gtx, a.theme, a.palette, a.ws, a.barIdx)
					a.barIdx = newBar
					if msg != "" {
						a.statusMsg = msg
						a.statusErr = false
					}
					if inspectMod != "" {
						a.activeTab = tabModules
						a.modulesTab.SelectModule(a.ws, a.barIdx, inspectMod)
					}
				case tabModules:
					if msg := a.modulesTab.Layout(gtx, a.theme, a.palette, a.ws, a.barIdx); msg != "" {
						a.statusMsg = msg
						a.statusErr = false
					}
				case tabStyles:
					if msg := a.stylesTab.Layout(gtx, a.theme, a.palette, a.ws); msg != "" {
						a.statusMsg = msg
						a.statusErr = false
					}
				case tabRaw:
					synced, msg := a.rawTab.Layout(gtx, a.theme, a.palette, a.ws)
					if synced {
						a.layoutTab.ForceSync(a.ws, a.barIdx)
						a.modulesTab.ForceResync(a.ws, a.barIdx)
						a.stylesTab.ForceResync()
						if a.syncTheme {
							a.refreshTheme()
						}
					}
					if msg != "" {
						a.statusMsg = msg
						a.statusErr = false
					}
				}
				return layout.Dimensions{Size: gtx.Constraints.Max}
			}),
		)
	})

	if confirmed, _ := a.diffModal.Layout(gtx, a.theme, a.palette); confirmed {
		res, err := waybar.ApplyAndReload(a.ws)
		if err != nil {
			a.statusMsg = "Apply failed: " + err.Error()
			a.statusErr = true
		} else {
			a.lastBackup = res.Backup
			if a.syncTheme {
				a.refreshTheme()
			}
			if res.WaybarAlive {
				a.statusMsg = fmt.Sprintf("Saved %d file(s) and reloaded Waybar (%s)", len(res.FilesWritten), res.ReloadMethod)
				a.statusErr = false
			} else if res.ErrorLog != "" {
				a.statusMsg = "Waybar failed to start: " + firstLine(res.ErrorLog)
				a.statusErr = true
			} else {
				a.statusMsg = fmt.Sprintf("Saved %d file(s) (%s)", len(res.FilesWritten), res.ReloadMethod)
				a.statusErr = false
			}
		}
	}

	if restoreEntry := a.backupsModal.Layout(gtx, a.theme, a.palette); restoreEntry != nil {
		if err := waybar.RestoreBackup(restoreEntry); err != nil {
			a.statusMsg = "Restore failed: " + err.Error()
			a.statusErr = true
		} else {
			a.reloadWorkspaceFromDisk(restoreEntry.ConfigDir)
			_, alive, errLog := waybar.ReloadWaybar(a.ws, true)
			if alive {
				a.statusMsg = "Restored backup " + restoreEntry.ID
				a.statusErr = false
			} else {
				a.statusMsg = "Restored backup " + restoreEntry.ID + ": " + firstLine(errLog)
				a.statusErr = errLog != ""
			}
		}
	}
}

func shortenHome(p string) string {
	parts := strings.Split(p, "/")
	if len(parts) >= 4 && parts[1] == "home" {
		return "~/" + strings.Join(parts[3:], "/")
	}
	return p
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if idx := strings.IndexByte(s, '\n'); idx != -1 {
		return s[:idx]
	}
	return s
}
