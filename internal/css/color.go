package css

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
)

// ColorSpec describes a parsed GTK CSS color value, retaining token/alpha info if present.
type ColorSpec struct {
	Raw       string
	Resolved  color.NRGBA
	Valid     bool
	IsToken   bool
	TokenName string
	HasAlpha  bool
	Alpha     float64
}

// BuildTokenMap creates a lookup table of @define-color tokens from one or more stylesheets.
func BuildTokenMap(sheets ...*Stylesheet) map[string]string {
	m := make(map[string]string)
	for _, ss := range sheets {
		if ss == nil {
			continue
		}
		for _, dc := range ss.DefineColors {
			m[dc.Name] = dc.Value
		}
	}
	return m
}

// ResolveColor parses a GTK CSS color expression (hex, rgb/rgba, @token, alpha(@token, a)).
func ResolveColor(expr string, tokens map[string]string) ColorSpec {
	spec := ColorSpec{Raw: strings.TrimSpace(expr), Alpha: 1.0}
	if spec.Raw == "" || spec.Raw == "transparent" {
		spec.Resolved = color.NRGBA{0, 0, 0, 0}
		spec.Valid = spec.Raw == "transparent"
		return spec
	}
	if strings.HasPrefix(spec.Raw, "alpha(") && strings.HasSuffix(spec.Raw, ")") {
		inner := spec.Raw[len("alpha(") : len(spec.Raw)-1]
		parts := splitTopComma(inner)
		if len(parts) == 2 {
			base := resolveInner(strings.TrimSpace(parts[0]), tokens, 0)
			if a, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64); err == nil && base.Valid {
				a = clamp01(a)
				spec.Valid = true
				spec.HasAlpha = true
				spec.Alpha = a
				spec.IsToken = base.IsToken
				spec.TokenName = base.TokenName
				c := base.Resolved
				c.A = uint8(float64(c.A) * a)
				spec.Resolved = c
				return spec
			}
		}
	}
	base := resolveInner(spec.Raw, tokens, 0)
	base.Raw = spec.Raw
	return base
}

func resolveInner(expr string, tokens map[string]string, depth int) ColorSpec {
	if depth > 8 {
		return ColorSpec{}
	}
	expr = strings.TrimSpace(expr)
	if strings.HasPrefix(expr, "@") {
		name := expr[1:]
		if val, ok := tokens[name]; ok {
			res := ResolveColor(val, tokens)
			res.IsToken = true
			res.TokenName = name
			return res
		}
		return ColorSpec{IsToken: true, TokenName: name}
	}
	if strings.HasPrefix(expr, "#") {
		c, ok := parseHexColor(expr)
		return ColorSpec{Resolved: c, Valid: ok, Alpha: float64(c.A) / 255.0}
	}
	if strings.HasPrefix(expr, "rgba(") && strings.HasSuffix(expr, ")") {
		parts := splitTopComma(expr[5 : len(expr)-1])
		if len(parts) == 4 {
			r, ok1 := parseChannel(parts[0])
			g, ok2 := parseChannel(parts[1])
			b, ok3 := parseChannel(parts[2])
			a, err := strconv.ParseFloat(strings.TrimSpace(parts[3]), 64)
			if ok1 && ok2 && ok3 && err == nil {
				a = clamp01(a)
				return ColorSpec{
					Resolved: color.NRGBA{R: r, G: g, B: b, A: uint8(a * 255)},
					Valid:    true,
					HasAlpha: true,
					Alpha:    a,
				}
			}
		}
	}
	if strings.HasPrefix(expr, "rgb(") && strings.HasSuffix(expr, ")") {
		parts := splitTopComma(expr[4 : len(expr)-1])
		if len(parts) == 3 {
			r, ok1 := parseChannel(parts[0])
			g, ok2 := parseChannel(parts[1])
			b, ok3 := parseChannel(parts[2])
			if ok1 && ok2 && ok3 {
				return ColorSpec{
					Resolved: color.NRGBA{R: r, G: g, B: b, A: 255},
					Valid:    true,
					Alpha:    1.0,
				}
			}
		}
	}
	return ColorSpec{}
}

// FormatHex formats NRGBA as #RRGGBB or #RRGGBBAA if translucent.
func FormatHex(c color.NRGBA) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)
}

// FormatTokenExpr builds either `@token` or `alpha(@token, 0.90)`.
func FormatTokenExpr(token string, alpha float64) string {
	if alpha >= 0.995 {
		return "@" + token
	}
	return fmt.Sprintf("alpha(@%s, %.2f)", token, clamp01(alpha))
}

func parseHexColor(s string) (color.NRGBA, bool) {
	h := strings.TrimPrefix(s, "#")
	switch len(h) {
	case 3:
		r, err1 := strconv.ParseUint(strings.Repeat(h[0:1], 2), 16, 8)
		g, err2 := strconv.ParseUint(strings.Repeat(h[1:2], 2), 16, 8)
		b, err3 := strconv.ParseUint(strings.Repeat(h[2:3], 2), 16, 8)
		if err1 == nil && err2 == nil && err3 == nil {
			return color.NRGBA{uint8(r), uint8(g), uint8(b), 255}, true
		}
	case 6:
		v, err := strconv.ParseUint(h, 16, 32)
		if err == nil {
			return color.NRGBA{uint8(v >> 16), uint8((v >> 8) & 0xff), uint8(v & 0xff), 255}, true
		}
	case 8:
		v, err := strconv.ParseUint(h, 16, 32)
		if err == nil {
			return color.NRGBA{uint8(v >> 24), uint8((v >> 16) & 0xff), uint8((v >> 8) & 0xff), uint8(v & 0xff)}, true
		}
	}
	return color.NRGBA{}, false
}

func parseChannel(s string) (uint8, bool) {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || v < 0 || v > 255 {
		return 0, false
	}
	return uint8(v), true
}

func splitTopComma(s string) []string {
	var parts []string
	depth := 0
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	parts = append(parts, s[start:])
	return parts
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
