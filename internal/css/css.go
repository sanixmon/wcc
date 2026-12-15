// Package css implements a surgical GTK CSS AST parser and editor for Waybar style.css and colors.css.
package css

import (
	"fmt"
	"strings"
)

// ItemKind distinguishes CSS top-level nodes.
type ItemKind int

const (
	ItemImport ItemKind = iota
	ItemDefineColor
	ItemRule
	ItemAtRule
)

// Declaration represents a `property: value;` pair inside a rule.
type Declaration struct {
	Property string
	Value    string
	Start    int // start of property name
	End      int // end after ';' (or end of value if missing ';')
	ValStart int // start of trimmed value
	ValEnd   int // end of trimmed value
	HasSemi  bool
}

// Rule represents a CSS selector block `selector { ... }`.
type Rule struct {
	Selector     string
	Start        int
	End          int
	OpenBrace    int
	CloseBrace   int
	Declarations []*Declaration
}

// DefineColor represents `@define-color name value;`.
type DefineColor struct {
	Name     string
	Value    string
	Start    int
	End      int
	ValStart int
	ValEnd   int
}

// Item represents any top-level entry in a CSS stylesheet.
type Item struct {
	Kind        ItemKind
	Start       int
	End         int
	ImportPath  string
	DefineColor *DefineColor
	Rule        *Rule
}

// Stylesheet holds the raw CSS source and parsed top-level items.
type Stylesheet struct {
	Source       string
	Items        []*Item
	Imports      []string
	DefineColors []*DefineColor
	Rules        []*Rule
}

// Parse parses a GTK CSS file while retaining exact byte spans for surgical edits.
func Parse(src string) (*Stylesheet, error) {
	p := &parser{src: src}
	ss := &Stylesheet{Source: src}
	for {
		p.skipWSAndComments()
		if p.pos >= len(p.src) {
			break
		}
		if p.src[p.pos] == '@' {
			item, err := p.parseAtRule()
			if err != nil {
				return nil, err
			}
			ss.Items = append(ss.Items, item)
			switch item.Kind {
			case ItemImport:
				ss.Imports = append(ss.Imports, item.ImportPath)
			case ItemDefineColor:
				ss.DefineColors = append(ss.DefineColors, item.DefineColor)
			}
		} else {
			item, err := p.parseRule()
			if err != nil {
				return nil, err
			}
			ss.Items = append(ss.Items, item)
			ss.Rules = append(ss.Rules, item.Rule)
		}
	}
	return ss, nil
}

type parser struct {
	src string
	pos int
}

func (p *parser) errAt(msg string) error {
	line := 1 + strings.Count(p.src[:min(p.pos, len(p.src))], "\n")
	return fmt.Errorf("css line %d: %s", line, msg)
}

func (p *parser) skipWSAndComments() {
	n := len(p.src)
	for p.pos < n {
		c := p.src[p.pos]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			p.pos++
			continue
		}
		if c == '/' && p.pos+1 < n && p.src[p.pos+1] == '*' {
			p.pos += 2
			for p.pos < n {
				if p.src[p.pos] == '*' && p.pos+1 < n && p.src[p.pos+1] == '/' {
					p.pos += 2
					break
				}
				p.pos++
			}
			continue
		}
		break
	}
}

func (p *parser) skipString(quote byte) {
	p.pos++
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if c == '\\' {
			p.pos += 2
			continue
		}
		p.pos++
		if c == quote {
			return
		}
	}
}

func (p *parser) parseAtRule() (*Item, error) {
	start := p.pos
	n := len(p.src)
	// Read header until ';' or '{'
	braceDepth := 0
	for p.pos < n {
		c := p.src[p.pos]
		if c == '"' || c == '\'' {
			p.skipString(c)
			continue
		}
		if c == '/' && p.pos+1 < n && p.src[p.pos+1] == '*' {
			p.skipWSAndComments()
			continue
		}
		if c == ';' && braceDepth == 0 {
			p.pos++
			break
		}
		if c == '{' {
			braceDepth++
			p.pos++
			continue
		}
		if c == '}' && braceDepth > 0 {
			braceDepth--
			p.pos++
			if braceDepth == 0 {
				break
			}
			continue
		}
		p.pos++
	}
	raw := strings.TrimSpace(p.src[start:p.pos])

	// @import "..." or @import url("...");
	if strings.HasPrefix(raw, "@import") {
		path := extractImportPath(raw)
		return &Item{Kind: ItemImport, Start: start, End: p.pos, ImportPath: path}, nil
	}

	// @define-color name value;
	if strings.HasPrefix(raw, "@define-color") {
		rest := strings.TrimSpace(strings.TrimPrefix(raw, "@define-color"))
		rest = strings.TrimSuffix(rest, ";")
		fields := strings.Fields(rest)
		if len(fields) >= 2 {
			name := fields[0]
			// Locate exact value span inside p.src[start:p.pos]
			nameIdx := strings.Index(p.src[start:p.pos], name)
			valSearchStart := start + nameIdx + len(name)
			rawAfterName := p.src[valSearchStart:p.pos]
			semiIdx := strings.LastIndexByte(rawAfterName, ';')
			valSlice := rawAfterName
			if semiIdx != -1 {
				valSlice = rawAfterName[:semiIdx]
			}
			leftTrim := len(valSlice) - len(strings.TrimLeft(valSlice, " \t\r\n"))
			rightTrim := len(strings.TrimRight(valSlice, " \t\r\n"))
			valStart := valSearchStart + leftTrim
			valEnd := valSearchStart + rightTrim
			dc := &DefineColor{
				Name:     name,
				Value:    p.src[valStart:valEnd],
				Start:    start,
				End:      p.pos,
				ValStart: valStart,
				ValEnd:   valEnd,
			}
			return &Item{Kind: ItemDefineColor, Start: start, End: p.pos, DefineColor: dc}, nil
		}
	}

	return &Item{Kind: ItemAtRule, Start: start, End: p.pos}, nil
}

func extractImportPath(raw string) string {
	for _, q := range []byte{'"', '\''} {
		i := strings.IndexByte(raw, q)
		if i != -1 {
			j := strings.IndexByte(raw[i+1:], q)
			if j != -1 {
				return raw[i+1 : i+1+j]
			}
		}
	}
	return ""
}

func (p *parser) parseRule() (*Item, error) {
	start := p.pos
	n := len(p.src)
	openBrace := -1
	for p.pos < n {
		c := p.src[p.pos]
		if c == '"' || c == '\'' {
			p.skipString(c)
			continue
		}
		if c == '/' && p.pos+1 < n && p.src[p.pos+1] == '*' {
			p.skipWSAndComments()
			continue
		}
		if c == '{' {
			openBrace = p.pos
			p.pos++
			break
		}
		p.pos++
	}
	if openBrace == -1 {
		return nil, p.errAt("expected '{' for CSS rule")
	}

	selector := cleanSelector(p.src[start:openBrace])
	rule := &Rule{
		Selector:  selector,
		Start:     start,
		OpenBrace: openBrace,
	}

	// Parse declarations inside { ... }
	for {
		p.skipWSAndComments()
		if p.pos >= n {
			return nil, p.errAt("unterminated CSS rule block")
		}
		if p.src[p.pos] == '}' {
			rule.CloseBrace = p.pos
			p.pos++
			rule.End = p.pos
			return &Item{Kind: ItemRule, Start: start, End: rule.End, Rule: rule}, nil
		}

		declStart := p.pos
		colonPos := -1
		for p.pos < n {
			c := p.src[p.pos]
			if c == ':' {
				colonPos = p.pos
				p.pos++
				break
			}
			if c == '}' || c == ';' {
				break
			}
			p.pos++
		}
		if colonPos == -1 {
			// Skip stray token until ';' or '}'
			for p.pos < n && p.src[p.pos] != ';' && p.src[p.pos] != '}' {
				p.pos++
			}
			if p.pos < n && p.src[p.pos] == ';' {
				p.pos++
			}
			continue
		}

		prop := strings.TrimSpace(p.src[declStart:colonPos])
		valRawStart := p.pos
		parenDepth := 0
		hasSemi := false
		valRawEnd := p.pos
		for p.pos < n {
			c := p.src[p.pos]
			if c == '"' || c == '\'' {
				p.skipString(c)
				valRawEnd = p.pos
				continue
			}
			if c == '(' {
				parenDepth++
				p.pos++
				valRawEnd = p.pos
				continue
			}
			if c == ')' && parenDepth > 0 {
				parenDepth--
				p.pos++
				valRawEnd = p.pos
				continue
			}
			if c == ';' && parenDepth == 0 {
				valRawEnd = p.pos
				hasSemi = true
				p.pos++
				break
			}
			if c == '}' && parenDepth == 0 {
				valRawEnd = p.pos
				break
			}
			p.pos++
			valRawEnd = p.pos
		}

		valSlice := p.src[valRawStart:valRawEnd]
		leftTrim := len(valSlice) - len(strings.TrimLeft(valSlice, " \t\r\n"))
		rightTrim := len(strings.TrimRight(valSlice, " \t\r\n"))
		valStart := valRawStart + leftTrim
		valEnd := valRawStart + rightTrim

		rule.Declarations = append(rule.Declarations, &Declaration{
			Property: prop,
			Value:    p.src[valStart:valEnd],
			Start:    declStart,
			End:      p.pos,
			ValStart: valStart,
			ValEnd:   valEnd,
			HasSemi:  hasSemi,
		})
	}
}

func cleanSelector(s string) string {
	// Strip inline /* ... */ comments from selector label while collapsing whitespace.
	var b strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '/' && i+1 < len(s) && s[i+1] == '*' {
			i += 2
			for i < len(s) {
				if s[i] == '*' && i+1 < len(s) && s[i+1] == '/' {
					i += 2
					break
				}
				i++
			}
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// GetDeclaration finds the last declaration matching prop in rule (CSS cascade semantics).
func (r *Rule) GetDeclaration(prop string) *Declaration {
	if r == nil {
		return nil
	}
	for i := len(r.Declarations) - 1; i >= 0; i-- {
		if r.Declarations[i].Property == prop {
			return r.Declarations[i]
		}
	}
	return nil
}

// SetDefineColor updates an existing @define-color or appends a new one.
func (s *Stylesheet) SetDefineColor(name, value string) error {
	for _, dc := range s.DefineColors {
		if dc.Name == name {
			newSrc := s.Source[:dc.ValStart] + value + s.Source[dc.ValEnd:]
			return s.reparse(newSrc)
		}
	}
	line := fmt.Sprintf("@define-color %s %s;\n", name, value)
	newSrc := s.Source
	if len(newSrc) > 0 && !strings.HasSuffix(newSrc, "\n") {
		newSrc += "\n"
	}
	newSrc += line
	return s.reparse(newSrc)
}

// DeleteDefineColor removes a @define-color rule by name.
func (s *Stylesheet) DeleteDefineColor(name string) error {
	for _, dc := range s.DefineColors {
		if dc.Name == name {
			start := dc.Start
			end := dc.End
			if end < len(s.Source) && s.Source[end] == '\n' {
				end++
			}
			newSrc := s.Source[:start] + s.Source[end:]
			return s.reparse(newSrc)
		}
	}
	return nil
}

// SetDeclaration sets or inserts a `prop: value;` declaration on ruleIdx.
func (s *Stylesheet) SetDeclaration(ruleIdx int, prop, value string) error {
	if ruleIdx < 0 || ruleIdx >= len(s.Rules) {
		return fmt.Errorf("rule index %d out of range", ruleIdx)
	}
	rule := s.Rules[ruleIdx]
	if decl := rule.GetDeclaration(prop); decl != nil {
		newSrc := s.Source[:decl.ValStart] + value + s.Source[decl.ValEnd:]
		return s.reparse(newSrc)
	}

	indent := detectDeclIndent(s.Source, rule)
	newDecl := fmt.Sprintf("%s%s: %s;\n", indent, prop, value)

	// Insert before '}' (after adding missing ';' to previous declaration if needed).
	if len(rule.Declarations) > 0 {
		last := rule.Declarations[len(rule.Declarations)-1]
		if !last.HasSemi {
			newSrc := s.Source[:last.ValEnd] + ";" + s.Source[last.ValEnd:rule.CloseBrace]
			if !strings.HasSuffix(newSrc, "\n") {
				newSrc += "\n"
			}
			newSrc += newDecl + s.Source[rule.CloseBrace:]
			return s.reparse(newSrc)
		}
	}

	prefix := s.Source[:rule.CloseBrace]
	if !strings.HasSuffix(prefix, "\n") {
		prefix += "\n"
	}
	newSrc := prefix + newDecl + s.Source[rule.CloseBrace:]
	return s.reparse(newSrc)
}

// DeleteDeclaration deletes all declarations matching prop on ruleIdx.
func (s *Stylesheet) DeleteDeclaration(ruleIdx int, prop string) error {
	if ruleIdx < 0 || ruleIdx >= len(s.Rules) {
		return fmt.Errorf("rule index %d out of range", ruleIdx)
	}
	rule := s.Rules[ruleIdx]
	for i := len(rule.Declarations) - 1; i >= 0; i-- {
		d := rule.Declarations[i]
		if d.Property != prop {
			continue
		}
		delStart := d.Start
		lineStart := strings.LastIndexByte(s.Source[:delStart], '\n')
		if lineStart >= rule.OpenBrace && strings.TrimSpace(s.Source[lineStart+1:delStart]) == "" {
			delStart = lineStart + 1
		}
		delEnd := d.End
		rest := s.Source[delEnd:rule.CloseBrace]
		if nl := strings.IndexByte(rest, '\n'); nl != -1 && strings.TrimSpace(rest[:nl]) == "" {
			delEnd += nl + 1
		}
		newSrc := s.Source[:delStart] + s.Source[delEnd:]
		return s.reparse(newSrc)
	}
	return nil
}

// AddRule appends a new CSS rule block at the end of the stylesheet.
func (s *Stylesheet) AddRule(selector string, props [][2]string) error {
	var b strings.Builder
	b.WriteString(s.Source)
	if len(s.Source) > 0 && !strings.HasSuffix(s.Source, "\n\n") {
		if !strings.HasSuffix(s.Source, "\n") {
			b.WriteByte('\n')
		}
		b.WriteByte('\n')
	}
	b.WriteString(selector)
	b.WriteString(" {\n")
	for _, kv := range props {
		b.WriteString(fmt.Sprintf("  %s: %s;\n", kv[0], kv[1]))
	}
	b.WriteString("}\n")
	return s.reparse(b.String())
}

func (s *Stylesheet) reparse(newSrc string) error {
	parsed, err := Parse(newSrc)
	if err != nil {
		return fmt.Errorf("internal edit produced invalid CSS: %w", err)
	}
	s.Source = parsed.Source
	s.Items = parsed.Items
	s.Imports = parsed.Imports
	s.DefineColors = parsed.DefineColors
	s.Rules = parsed.Rules
	return nil
}

func detectDeclIndent(src string, rule *Rule) string {
	if len(rule.Declarations) > 0 {
		d := rule.Declarations[0]
		nl := strings.LastIndexByte(src[:d.Start], '\n')
		if nl >= rule.OpenBrace {
			ind := src[nl+1 : d.Start]
			if strings.TrimSpace(ind) == "" && len(ind) > 0 {
				return ind
			}
		}
	}
	return "  "
}
