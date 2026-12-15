package ui

import (
	"image/color"
	"math"

	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"github.com/sanixmon/wcc/internal/css"
	"github.com/sanixmon/wcc/internal/waybar"
)

// Design Values spacing scale (dp/px): 0, 2, 4, 8, 12, 16, 24, 32.
const (
	sp0  = 0
	sp2  = 2
	sp4  = 4
	sp8  = 8
	sp12 = 12
	sp16 = 16
	sp24 = 24
	sp32 = 32
)

// Palette defines the approved dark neutral surfaces and single accent color.
type Palette struct {
	Backdrop    color.NRGBA // #000000
	Bg          color.NRGBA // #181818
	Surface     color.NRGBA // #1F1F1F
	SurfaceHigh color.NRGBA // #272727
	Border      color.NRGBA // #313131
	Text        color.NRGBA // #F4F4F4
	TextMuted   color.NRGBA // #9B9B9B
	Accent      color.NRGBA // Wallust @primary when available, else #E5E5E5
	AccentFg    color.NRGBA
	Danger      color.NRGBA // Restrained error indicator
}

// DefaultDarkPalette returns the neutral dark palette from Design Values,
// automatically adopting the wallust accent from ws when available.
func DefaultDarkPalette(ws *waybar.Workspace) Palette {
	p := Palette{
		Backdrop:    hex(0x000000),
		Bg:          hex(0x181818),
		Surface:     hex(0x1F1F1F),
		SurfaceHigh: hex(0x272727),
		Border:      hex(0x313131),
		Text:        hex(0xF4F4F4),
		TextMuted:   hex(0x9B9B9B),
		Accent:      hex(0xE5E5E5),
		AccentFg:    hex(0x181818),
		Danger:      hex(0xDC6B6B),
	}

	if ws != nil {
		tokens := ws.TokenMap()
		if len(tokens) > 0 {
			for _, name := range []string{"primary", "color9", "color4", "color6"} {
				if raw, ok := tokens[name]; ok {
					sp := css.ResolveColor(raw, tokens)
					if sp.Valid && sp.Resolved.A > 40 {
						c := capSaturation(sp.Resolved, 0.75)
						c.A = 255
						p.Accent = c
						if luminance(c) > 0.52 {
							p.AccentFg = hex(0x181818)
						} else {
							p.AccentFg = hex(0xFFFFFF)
						}
						break
					}
				}
			}
		}
	}
	return p
}

// SyncPaletteFromCSS snaps surfaces to approved dark tones while pulling
// the wallust accent and error tint when available.
func SyncPaletteFromCSS(ws *waybar.Workspace) Palette {
	p := DefaultDarkPalette(ws)
	if ws == nil {
		return p
	}
	tokens := ws.TokenMap()
	if len(tokens) == 0 {
		return p
	}
	if raw, ok := tokens["error"]; ok {
		sp := css.ResolveColor(raw, tokens)
		if sp.Valid && sp.Resolved.A > 40 {
			c := capSaturation(sp.Resolved, 0.72)
			c.A = 255
			p.Danger = c
		}
	}
	return p
}

// NewGioTheme constructs a Material theme with bundled Geist & Geist Mono faces.
func NewGioTheme(p Palette) *material.Theme {
	th := material.NewTheme()
	if coll := loadGeistCollection(); len(coll) > 0 {
		th.Shaper = text.NewShaper(text.WithCollection(coll))
		th.Face = "Geist"
	}
	th.TextSize = unit.Sp(14)
	th.Palette = material.Palette{
		Bg:         p.Bg,
		Fg:         p.Text,
		ContrastBg: p.Accent,
		ContrastFg: p.AccentFg,
	}
	return th
}

func hex(v uint32) color.NRGBA {
	return color.NRGBA{
		R: uint8((v >> 16) & 0xff),
		G: uint8((v >> 8) & 0xff),
		B: uint8(v & 0xff),
		A: 255,
	}
}

func luminance(c color.NRGBA) float64 {
	return (0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)) / 255.0
}

// capSaturation keeps accent colors under maxSat (e.g. 0.75) so they sit calmly with neutrals.
func capSaturation(c color.NRGBA, maxSat float64) color.NRGBA {
	r := float64(c.R) / 255.0
	g := float64(c.G) / 255.0
	b := float64(c.B) / 255.0
	mx := math.Max(r, math.Max(g, b))
	mn := math.Min(r, math.Min(g, b))
	l := (mx + mn) / 2.0
	if mx == mn {
		return c
	}
	d := mx - mn
	var s float64
	if l > 0.5 {
		s = d / (2.0 - mx - mn)
	} else {
		s = d / (mx + mn)
	}
	if s <= maxSat {
		return c
	}
	var h float64
	switch mx {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	case b:
		h = (r-g)/d + 4
	}
	h /= 6.0
	nr, ng, nb := hslToRGB(h, maxSat, l)
	return color.NRGBA{
		R: uint8(math.Round(nr * 255)),
		G: uint8(math.Round(ng * 255)),
		B: uint8(math.Round(nb * 255)),
		A: c.A,
	}
}

func hslToRGB(h, s, l float64) (float64, float64, float64) {
	var q float64
	if l < 0.5 {
		q = l * (1 + s)
	} else {
		q = l + s - l*s
	}
	p := 2*l - q
	hue2rgb := func(t float64) float64 {
		if t < 0 {
			t += 1
		}
		if t > 1 {
			t -= 1
		}
		if t < 1.0/6.0 {
			return p + (q-p)*6*t
		}
		if t < 1.0/2.0 {
			return q
		}
		if t < 2.0/3.0 {
			return p + (q-p)*(2.0/3.0-t)*6
		}
		return p
	}
	return hue2rgb(h + 1.0/3.0), hue2rgb(h), hue2rgb(h - 1.0/3.0)
}

func withAlpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}
