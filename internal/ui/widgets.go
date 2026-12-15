package ui

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// nestedRadius applies `inner = outer - gap` for gaps under 32dp when result > 2.
func nestedRadius(outer, gap float32) float32 {
	if gap >= 32 {
		return outer
	}
	res := outer - gap
	if res > 2 {
		return res
	}
	return 0
}

func fillBackground(gtx layout.Context, c color.NRGBA) layout.Dimensions {
	paint.FillShape(gtx.Ops, c, clip.Rect{Max: gtx.Constraints.Max}.Op())
	return layout.Dimensions{Size: gtx.Constraints.Max}
}

// surfaceBox renders a flat elevated surface with optional border and uniform padding.
func surfaceBox(gtx layout.Context, bg, border color.NRGBA, radiusDp, padDp float32, w layout.Widget) layout.Dimensions {
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			r := gtx.Dp(unit.Dp(radiusDp))
			rect := image.Rectangle{Max: gtx.Constraints.Min}
			rr := clip.UniformRRect(rect, r)
			paint.FillShape(gtx.Ops, bg, rr.Op(gtx.Ops))
			if border.A > 0 {
				paint.FillShape(gtx.Ops, border, clip.Stroke{Path: rr.Path(gtx.Ops), Width: 1}.Op())
			}
			return layout.Dimensions{Size: gtx.Constraints.Min}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			if padDp <= 0 {
				return w(gtx)
			}
			return layout.UniformInset(unit.Dp(padDp)).Layout(gtx, w)
		}),
	)
}

// roundedCard keeps compatibility while delegating to surfaceBox with clean nested spacing.
func roundedCard(gtx layout.Context, bg, border color.NRGBA, radiusDp, padDp float32, w layout.Widget) layout.Dimensions {
	return surfaceBox(gtx, bg, border, radiusDp, padDp, w)
}

type buttonStyle struct {
	bg        color.NRGBA
	fg        color.NRGBA
	border    color.NRGBA
	focusRing color.NRGBA
	radiusDp  float32
	padV      float32
	padH      float32
	textSp    unit.Sp
	enabled   bool
}

// pillButton renders a header/main action button (8dp vertical, 12dp horizontal padding, SemiBold).
func pillButton(gtx layout.Context, th *material.Theme, clk *widget.Clickable, label string, bg, fg, border color.NRGBA) layout.Dimensions {
	return renderButton(gtx, th, clk, label, buttonStyle{
		bg:        bg,
		fg:        fg,
		border:    border,
		focusRing: lighten(fg, 0),
		radiusDp:  4,
		padV:      sp8,
		padH:      sp12,
		textSp:    14,
		enabled:   true,
	})
}

// mainButton renders a primary CTA button (16sp semibold, 8dp x 12dp padding).
func mainButton(gtx layout.Context, th *material.Theme, clk *widget.Clickable, label string, pal Palette, enabled bool) layout.Dimensions {
	return renderButton(gtx, th, clk, label, buttonStyle{
		bg:        pal.Accent,
		fg:        pal.AccentFg,
		border:    color.NRGBA{},
		focusRing: pal.Text,
		radiusDp:  4,
		padV:      sp8,
		padH:      sp12,
		textSp:    16,
		enabled:   enabled,
	})
}

// compactButton renders a dense row/toolbar action with explicit enabled state.
func compactButton(gtx layout.Context, th *material.Theme, clk *widget.Clickable, label string, bg, fg, border color.NRGBA, enabled bool) layout.Dimensions {
	return renderButton(gtx, th, clk, label, buttonStyle{
		bg:        bg,
		fg:        fg,
		border:    border,
		focusRing: fg,
		radiusDp:  4,
		padV:      sp4,
		padH:      sp8,
		textSp:    14,
		enabled:   enabled,
	})
}

func renderButton(gtx layout.Context, th *material.Theme, clk *widget.Clickable, label string, st buttonStyle) layout.Dimensions {
	if !st.enabled {
		// Drain pending clicks when disabled and render muted non-interactive surface.
		for clk.Clicked(gtx) {
		}
		dimBg := withAlpha(st.bg, 110)
		dimFg := withAlpha(st.fg, 110)
		return layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				r := gtx.Dp(unit.Dp(st.radiusDp))
				rr := clip.UniformRRect(image.Rectangle{Max: gtx.Constraints.Min}, r)
				paint.FillShape(gtx.Ops, dimBg, rr.Op(gtx.Ops))
				return layout.Dimensions{Size: gtx.Constraints.Min}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{
					Top:    unit.Dp(st.padV),
					Bottom: unit.Dp(st.padV),
					Left:   unit.Dp(st.padH),
					Right:  unit.Dp(st.padH),
				}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					lbl := material.Label(th, st.textSp, label)
					lbl.Color = dimFg
					lbl.Font.Weight = font.SemiBold
					lbl.MaxLines = 1
					return lbl.Layout(gtx)
				})
			}),
		)
	}

	return clk.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		bg := st.bg
		yOff := 0
		if clk.Pressed() {
			bg = darkenRGB(bg, 14)
			yOff = gtx.Dp(1)
		} else if clk.Hovered() {
			bg = lighten(bg, 12)
		}
		focused := gtx.Focused(clk)

		trans := op.Offset(image.Pt(0, yOff)).Push(gtx.Ops)
		dims := layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				r := gtx.Dp(unit.Dp(st.radiusDp))
				rect := image.Rectangle{Max: gtx.Constraints.Min}
				rr := clip.UniformRRect(rect, r)
				paint.FillShape(gtx.Ops, bg, rr.Op(gtx.Ops))
				if focused {
					paint.FillShape(gtx.Ops, st.focusRing, clip.Stroke{Path: rr.Path(gtx.Ops), Width: 1.5}.Op())
				} else if st.border.A > 0 {
					paint.FillShape(gtx.Ops, st.border, clip.Stroke{Path: rr.Path(gtx.Ops), Width: 1}.Op())
				}
				return layout.Dimensions{Size: gtx.Constraints.Min}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{
					Top:    unit.Dp(st.padV),
					Bottom: unit.Dp(st.padV),
					Left:   unit.Dp(st.padH),
					Right:  unit.Dp(st.padH),
				}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					lbl := material.Label(th, st.textSp, label)
					lbl.Color = st.fg
					lbl.Font.Weight = font.SemiBold
					lbl.MaxLines = 1
					return lbl.Layout(gtx)
				})
			}),
		)
		trans.Pop()
		return dims
	})
}

// smallBadge renders a square 2dp tag instead of pill-shaped capsules.
func smallBadge(gtx layout.Context, th *material.Theme, label string, bg, fg color.NRGBA) layout.Dimensions {
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			r := gtx.Dp(unit.Dp(sp2))
			rr := clip.UniformRRect(image.Rectangle{Max: gtx.Constraints.Min}, r)
			paint.FillShape(gtx.Ops, bg, rr.Op(gtx.Ops))
			return layout.Dimensions{Size: gtx.Constraints.Min}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(sp2), Bottom: unit.Dp(sp2), Left: unit.Dp(sp8), Right: unit.Dp(sp8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				lbl := material.Label(th, 12, label)
				lbl.Color = fg
				lbl.Font.Weight = font.Medium
				lbl.Font.Typeface = "Geist Mono"
				lbl.MaxLines = 1
				return lbl.Layout(gtx)
			})
		}),
	)
}

func inputFieldBox(gtx layout.Context, th *material.Theme, pal Palette, ed *widget.Editor, hint string) layout.Dimensions {
	return validatedInputBox(gtx, th, pal, ed, hint, "")
}

func validatedInputBox(gtx layout.Context, th *material.Theme, pal Palette, ed *widget.Editor, hint string, errText string) layout.Dimensions {
	border := pal.Border
	if errText != "" {
		border = pal.Danger
	} else if gtx.Focused(ed) {
		border = pal.Accent
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return surfaceBox(gtx, pal.Bg, border, sp4, sp8, func(gtx layout.Context) layout.Dimensions {
				me := material.Editor(th, ed, hint)
				me.Color = pal.Text
				me.HintColor = pal.TextMuted
				me.TextSize = unit.Sp(14)
				return me.Layout(gtx)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if errText == "" {
				return layout.Dimensions{}
			}
			return layout.Inset{Top: unit.Dp(sp4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				lbl := material.Label(th, 12, errText)
				lbl.Color = pal.Danger
				return lbl.Layout(gtx)
			})
		}),
	)
}

func swatchBox(gtx layout.Context, pal Palette, c color.NRGBA, sizeDp float32) layout.Dimensions {
	px := gtx.Dp(unit.Dp(sizeDp))
	sz := image.Pt(px, px)
	rr := clip.UniformRRect(image.Rectangle{Max: sz}, gtx.Dp(unit.Dp(sp4)))
	paint.FillShape(gtx.Ops, pal.Bg, rr.Op(gtx.Ops))
	paint.FillShape(gtx.Ops, c, rr.Op(gtx.Ops))
	paint.FillShape(gtx.Ops, pal.Border, clip.Stroke{Path: rr.Path(gtx.Ops), Width: 1}.Op())
	return layout.Dimensions{Size: sz}
}

func hRule(gtx layout.Context, c color.NRGBA) layout.Dimensions {
	h := gtx.Dp(unit.Dp(1))
	sz := image.Pt(gtx.Constraints.Max.X, h)
	paint.FillShape(gtx.Ops, c, clip.Rect{Max: sz}.Op())
	return layout.Dimensions{Size: sz}
}

func lighten(c color.NRGBA, delta uint8) color.NRGBA {
	add := func(v uint8) uint8 {
		if int(v)+int(delta) > 255 {
			return 255
		}
		return v + delta
	}
	return color.NRGBA{R: add(c.R), G: add(c.G), B: add(c.B), A: c.A}
}

func darkenRGB(c color.NRGBA, delta uint8) color.NRGBA {
	sub := func(v uint8) uint8 {
		if int(v)-int(delta) < 0 {
			return 0
		}
		return v - delta
	}
	return color.NRGBA{R: sub(c.R), G: sub(c.G), B: sub(c.B), A: c.A}
}
