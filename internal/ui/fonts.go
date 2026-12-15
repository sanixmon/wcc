package ui

import (
	"embed"
	"sync"

	"gioui.org/font"
	"gioui.org/font/opentype"
)

//go:embed fonts/*.ttf
var embeddedFonts embed.FS

var (
	geistOnce sync.Once
	geistColl []font.FontFace
)

func loadGeistCollection() []font.FontFace {
	geistOnce.Do(func() {
		specs := []struct {
			file     string
			typeface font.Typeface
			weight   font.Weight
		}{
			{"fonts/Geist-Regular.ttf", "Geist", font.Normal},
			{"fonts/Geist-Medium.ttf", "Geist", font.Medium},
			{"fonts/Geist-SemiBold.ttf", "Geist", font.SemiBold},
			{"fonts/Geist-Bold.ttf", "Geist", font.Bold},
			{"fonts/GeistMono-Regular.ttf", "Geist Mono", font.Normal},
			{"fonts/GeistMono-Medium.ttf", "Geist Mono", font.Medium},
			{"fonts/GeistMono-SemiBold.ttf", "Geist Mono", font.SemiBold},
			{"fonts/GeistMono-Bold.ttf", "Geist Mono", font.Bold},
			// Register "monospace" alias so Gio editors/code blocks resolve to Geist Mono.
			{"fonts/GeistMono-Regular.ttf", "monospace", font.Normal},
			{"fonts/GeistMono-Medium.ttf", "monospace", font.Medium},
			{"fonts/GeistMono-SemiBold.ttf", "monospace", font.SemiBold},
			{"fonts/GeistMono-Bold.ttf", "monospace", font.Bold},
		}
		for _, sp := range specs {
			data, err := embeddedFonts.ReadFile(sp.file)
			if err != nil {
				continue
			}
			face, err := opentype.Parse(data)
			if err != nil {
				continue
			}
			geistColl = append(geistColl, font.FontFace{
				Font: font.Font{
					Typeface: sp.typeface,
					Weight:   sp.weight,
					Style:    font.Regular,
				},
				Face: face,
			})
		}
	})
	return geistColl
}
