// Package jsonc implements a comment- and formatting-preserving JSONC parser and surgical editor.
package jsonc

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Kind identifies the JSONC node type.
type Kind int

const (
	KindObject Kind = iota
	KindArray
	KindString
	KindNumber
	KindBool
	KindNull
)

// Entry represents a key-value entry inside a JSONC object.
type Entry struct {
	Key        string
	KeyStart   int // byte offset of opening quote
	KeyEnd     int // byte offset after closing quote
	ColonPos   int // byte offset of ':'
	Value      *Node
	CommaPos   int // byte offset of trailing ',' if present, else -1
	EntryStart int // start offset of key (same as KeyStart)
	EntryEnd   int // end offset of Value
}

// Node represents a parsed JSONC value with exact byte offsets into Document.Source.
type Node struct {
	Kind       Kind
	Start      int
	End        int
	Raw        string
	StrVal     string
	BoolVal    bool
	NumVal     float64
	Entries    []*Entry // for KindObject
	Elements   []*Node  // for KindArray
	ElemCommas []int    // trailing comma byte offset per element (-1 if none)
}

// Document holds the raw JSONC text and its parsed root node.
type Document struct {
	Source string
	Root   *Node
}

// PathSeg addresses a child inside an object (Key) or array (Index).
type PathSeg struct {
	Key     string
	Index   int
	IsIndex bool
}

// KeySeg returns an object-key path segment.
func KeySeg(k string) PathSeg { return PathSeg{Key: k} }

// IdxSeg returns an array-index path segment.
func IdxSeg(i int) PathSeg { return PathSeg{Index: i, IsIndex: true} }

// Parse parses a JSONC string into a Document with exact byte spans.
func Parse(src string) (*Document, error) {
	p := &parser{src: src}
	p.skipWSAndComments()
	if p.pos >= len(p.src) {
		return nil, errors.New("empty JSONC document")
	}
	root, err := p.parseValue()
	if err != nil {
		return nil, err
	}
	p.skipWSAndComments()
	if p.pos < len(p.src) {
		return nil, p.errAt("unexpected trailing content")
	}
	return &Document{Source: src, Root: root}, nil
}

// Strip converts JSONC into standard JSON by removing comments and trailing commas
// while preserving newlines so line numbers stay aligned.
func Strip(src string) string {
	var out bytes.Buffer
	out.Grow(len(src))
	i := 0
	n := len(src)
	inStr := false
	for i < n {
		c := src[i]
		if inStr {
			out.WriteByte(c)
			if c == '\\' && i+1 < n {
				i++
				out.WriteByte(src[i])
			} else if c == '"' {
				inStr = false
			}
			i++
			continue
		}
		if c == '"' {
			inStr = true
			out.WriteByte(c)
			i++
			continue
		}
		if c == '/' && i+1 < n && src[i+1] == '/' {
			out.WriteString("  ")
			i += 2
			for i < n && src[i] != '\n' {
				out.WriteByte(' ')
				i++
			}
			continue
		}
		if c == '/' && i+1 < n && src[i+1] == '*' {
			out.WriteString("  ")
			i += 2
			for i < n {
				if src[i] == '*' && i+1 < n && src[i+1] == '/' {
					out.WriteString("  ")
					i += 2
					break
				}
				if src[i] == '\n' {
					out.WriteByte('\n')
				} else {
					out.WriteByte(' ')
				}
				i++
			}
			continue
		}
		out.WriteByte(c)
		i++
	}

	// Second pass: remove trailing commas before '}' or ']'.
	raw := out.Bytes()
	res := make([]byte, len(raw))
	copy(res, raw)
	inStr = false
	for idx := 0; idx < len(res); idx++ {
		c := res[idx]
		if inStr {
			if c == '\\' && idx+1 < len(res) {
				idx++
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '"' {
			inStr = true
			continue
		}
		if c == ',' {
			j := idx + 1
			for j < len(res) && (res[j] == ' ' || res[j] == '\t' || res[j] == '\n' || res[j] == '\r') {
				j++
			}
			if j < len(res) && (res[j] == '}' || res[j] == ']') {
				res[idx] = ' '
			}
		}
	}
	return string(res)
}

type parser struct {
	src string
	pos int
}

func (p *parser) errAt(msg string) error {
	line := 1 + strings.Count(p.src[:min(p.pos, len(p.src))], "\n")
	lastNL := strings.LastIndexByte(p.src[:min(p.pos, len(p.src))], '\n')
	col := p.pos - lastNL
	return fmt.Errorf("line %d, col %d: %s", line, col, msg)
}

func (p *parser) skipWSAndComments() {
	n := len(p.src)
	for p.pos < n {
		c := p.src[p.pos]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			p.pos++
			continue
		}
		if c == '/' && p.pos+1 < n {
			if p.src[p.pos+1] == '/' {
				p.pos += 2
				for p.pos < n && p.src[p.pos] != '\n' {
					p.pos++
				}
				continue
			}
			if p.src[p.pos+1] == '*' {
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
		}
		break
	}
}

func (p *parser) parseValue() (*Node, error) {
	p.skipWSAndComments()
	if p.pos >= len(p.src) {
		return nil, p.errAt("unexpected end of input")
	}
	switch p.src[p.pos] {
	case '{':
		return p.parseObject()
	case '[':
		return p.parseArray()
	case '"':
		return p.parseStringNode()
	case 't', 'f':
		return p.parseBool()
	case 'n':
		return p.parseNull()
	default:
		if p.src[p.pos] == '-' || (p.src[p.pos] >= '0' && p.src[p.pos] <= '9') {
			return p.parseNumber()
		}
		return nil, p.errAt(fmt.Sprintf("unexpected character %q", p.src[p.pos]))
	}
}

func (p *parser) parseObject() (*Node, error) {
	start := p.pos
	p.pos++ // '{'
	node := &Node{Kind: KindObject, Start: start}
	for {
		p.skipWSAndComments()
		if p.pos >= len(p.src) {
			return nil, p.errAt("unterminated object")
		}
		if p.src[p.pos] == '}' {
			p.pos++
			node.End = p.pos
			node.Raw = p.src[start:node.End]
			return node, nil
		}
		if p.src[p.pos] != '"' {
			return nil, p.errAt("expected object key string")
		}
		keyNode, err := p.parseStringNode()
		if err != nil {
			return nil, err
		}
		p.skipWSAndComments()
		if p.pos >= len(p.src) || p.src[p.pos] != ':' {
			return nil, p.errAt("expected ':' after object key")
		}
		colonPos := p.pos
		p.pos++
		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		p.skipWSAndComments()
		commaPos := -1
		if p.pos < len(p.src) && p.src[p.pos] == ',' {
			commaPos = p.pos
			p.pos++
		}
		entry := &Entry{
			Key:        keyNode.StrVal,
			KeyStart:   keyNode.Start,
			KeyEnd:     keyNode.End,
			ColonPos:   colonPos,
			Value:      val,
			CommaPos:   commaPos,
			EntryStart: keyNode.Start,
			EntryEnd:   val.End,
		}
		node.Entries = append(node.Entries, entry)
		if commaPos == -1 {
			p.skipWSAndComments()
			if p.pos >= len(p.src) || p.src[p.pos] != '}' {
				return nil, p.errAt("expected ',' or '}' in object")
			}
		}
	}
}

func (p *parser) parseArray() (*Node, error) {
	start := p.pos
	p.pos++ // '['
	node := &Node{Kind: KindArray, Start: start}
	for {
		p.skipWSAndComments()
		if p.pos >= len(p.src) {
			return nil, p.errAt("unterminated array")
		}
		if p.src[p.pos] == ']' {
			p.pos++
			node.End = p.pos
			node.Raw = p.src[start:node.End]
			return node, nil
		}
		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		p.skipWSAndComments()
		commaPos := -1
		if p.pos < len(p.src) && p.src[p.pos] == ',' {
			commaPos = p.pos
			p.pos++
		}
		node.Elements = append(node.Elements, val)
		node.ElemCommas = append(node.ElemCommas, commaPos)
		if commaPos == -1 {
			p.skipWSAndComments()
			if p.pos >= len(p.src) || p.src[p.pos] != ']' {
				return nil, p.errAt("expected ',' or ']' in array")
			}
		}
	}
}

func (p *parser) parseStringNode() (*Node, error) {
	start := p.pos
	p.pos++ // '"'
	n := len(p.src)
	for p.pos < n {
		c := p.src[p.pos]
		if c == '\\' {
			p.pos += 2
			continue
		}
		if c == '"' {
			p.pos++
			raw := p.src[start:p.pos]
			var s string
			if err := json.Unmarshal([]byte(raw), &s); err != nil {
				return nil, p.errAt("invalid string literal: " + err.Error())
			}
			return &Node{
				Kind:   KindString,
				Start:  start,
				End:    p.pos,
				Raw:    raw,
				StrVal: s,
			}, nil
		}
		if c < 0x20 {
			return nil, p.errAt("unescaped control character in string")
		}
		_, size := utf8.DecodeRuneInString(p.src[p.pos:])
		p.pos += size
	}
	return nil, p.errAt("unterminated string literal")
}

func (p *parser) parseBool() (*Node, error) {
	start := p.pos
	if strings.HasPrefix(p.src[p.pos:], "true") {
		p.pos += 4
		return &Node{Kind: KindBool, Start: start, End: p.pos, Raw: "true", BoolVal: true}, nil
	}
	if strings.HasPrefix(p.src[p.pos:], "false") {
		p.pos += 5
		return &Node{Kind: KindBool, Start: start, End: p.pos, Raw: "false", BoolVal: false}, nil
	}
	return nil, p.errAt("invalid literal")
}

func (p *parser) parseNull() (*Node, error) {
	start := p.pos
	if strings.HasPrefix(p.src[p.pos:], "null") {
		p.pos += 4
		return &Node{Kind: KindNull, Start: start, End: p.pos, Raw: "null"}, nil
	}
	return nil, p.errAt("invalid literal")
}

func (p *parser) parseNumber() (*Node, error) {
	start := p.pos
	n := len(p.src)
	for p.pos < n {
		c := p.src[p.pos]
		if (c >= '0' && c <= '9') || c == '-' || c == '+' || c == '.' || c == 'e' || c == 'E' {
			p.pos++
			continue
		}
		break
	}
	raw := p.src[start:p.pos]
	val, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return nil, p.errAt("invalid number: " + raw)
	}
	return &Node{Kind: KindNumber, Start: start, End: p.pos, Raw: raw, NumVal: val}, nil
}

// Get looks up a key on an object Node.
func (n *Node) Get(key string) *Node {
	if n == nil || n.Kind != KindObject {
		return nil
	}
	for _, e := range n.Entries {
		if e.Key == key {
			return e.Value
		}
	}
	return nil
}

// Index returns element i on an array Node.
func (n *Node) Index(i int) *Node {
	if n == nil || n.Kind != KindArray || i < 0 || i >= len(n.Elements) {
		return nil
	}
	return n.Elements[i]
}

// AsString returns string value and ok.
func (n *Node) AsString() (string, bool) {
	if n == nil || n.Kind != KindString {
		return "", false
	}
	return n.StrVal, true
}

// AsBool returns bool value and ok.
func (n *Node) AsBool() (bool, bool) {
	if n == nil || n.Kind != KindBool {
		return false, false
	}
	return n.BoolVal, true
}

// AsFloat returns numeric value as float64 and ok.
func (n *Node) AsFloat() (float64, bool) {
	if n == nil || n.Kind != KindNumber {
		return 0, false
	}
	return n.NumVal, true
}

// AsInt returns numeric value as int and ok.
func (n *Node) AsInt() (int, bool) {
	if n == nil || n.Kind != KindNumber {
		return 0, false
	}
	return int(n.NumVal), true
}

// AsStringSlice returns an array of strings if all elements are strings.
func (n *Node) AsStringSlice() ([]string, bool) {
	if n == nil || n.Kind != KindArray {
		return nil, false
	}
	out := make([]string, 0, len(n.Elements))
	for _, el := range n.Elements {
		s, ok := el.AsString()
		if !ok {
			return nil, false
		}
		out = append(out, s)
	}
	return out, true
}

// Resolve walks a PathSeg slice starting from Doc.Root.
func (d *Document) Resolve(path ...PathSeg) *Node {
	cur := d.Root
	for _, seg := range path {
		if cur == nil {
			return nil
		}
		if seg.IsIndex {
			cur = cur.Index(seg.Index)
		} else {
			cur = cur.Get(seg.Key)
		}
	}
	return cur
}

// SetAtPath sets or inserts a key inside an object addressed by parentPath.
// valJSON must be valid JSON/JSONC literal text. Comments outside the replaced range are preserved.
func (d *Document) SetAtPath(parentPath []PathSeg, key string, valJSON string) error {
	parent := d.Resolve(parentPath...)
	if parent == nil {
		return fmt.Errorf("parent path not found")
	}
	if parent.Kind != KindObject {
		return fmt.Errorf("target parent is not an object")
	}

	// Update existing key in-place.
	for _, e := range parent.Entries {
		if e.Key == key {
			indent := detectLineIndent(d.Source, e.EntryStart)
			indentedVal := indentMultiline(valJSON, indent)
			newSrc := d.Source[:e.Value.Start] + indentedVal + d.Source[e.Value.End:]
			return d.reparse(newSrc)
		}
	}

	// Insert new key before closing '}'.
	closePos := parent.End - 1
	outerIndent := detectLineIndent(d.Source, parent.Start)
	entryIndent := detectChildIndent(d.Source, parent, outerIndent)
	keyJSON, _ := json.Marshal(key)
	indentedVal := indentMultiline(valJSON, entryIndent)
	newEntry := fmt.Sprintf("%s%s: %s", entryIndent, string(keyJSON), indentedVal)

	if len(parent.Entries) == 0 {
		// Empty object `{}` or `{\n}` -> insert cleanly.
		inner := d.Source[parent.Start+1 : closePos]
		var replacement string
		if strings.Contains(inner, "\n") {
			replacement = "\n" + newEntry + "\n" + outerIndent
		} else {
			replacement = "\n" + newEntry + "\n" + outerIndent
		}
		newSrc := d.Source[:parent.Start+1] + replacement + d.Source[closePos:]
		return d.reparse(newSrc)
	}

	last := parent.Entries[len(parent.Entries)-1]
	// Ensure trailing comma after last entry value (before any inline comment on that line).
	var b strings.Builder
	if last.CommaPos != -1 {
		b.WriteString(d.Source[:last.CommaPos+1])
		restStart := last.CommaPos + 1
		// Keep inline comment on the same line as the last entry if any.
		lineEnd := strings.IndexByte(d.Source[restStart:closePos], '\n')
		if lineEnd != -1 {
			b.WriteString(d.Source[restStart : restStart+lineEnd])
			b.WriteByte('\n')
			b.WriteString(newEntry)
			b.WriteString(d.Source[restStart+lineEnd:])
		} else {
			b.WriteByte('\n')
			b.WriteString(newEntry)
			b.WriteByte('\n')
			b.WriteString(outerIndent)
			b.WriteString(d.Source[closePos:])
		}
	} else {
		b.WriteString(d.Source[:last.Value.End])
		b.WriteByte(',')
		restStart := last.Value.End
		lineEnd := strings.IndexByte(d.Source[restStart:closePos], '\n')
		if lineEnd != -1 {
			b.WriteString(d.Source[restStart : restStart+lineEnd])
			b.WriteByte('\n')
			b.WriteString(newEntry)
			b.WriteString(d.Source[restStart+lineEnd:])
		} else {
			b.WriteByte('\n')
			b.WriteString(newEntry)
			b.WriteByte('\n')
			b.WriteString(outerIndent)
			b.WriteString(d.Source[closePos:])
		}
	}
	return d.reparse(b.String())
}

// DeleteAtPath removes a key from the object addressed by parentPath.
func (d *Document) DeleteAtPath(parentPath []PathSeg, key string) error {
	parent := d.Resolve(parentPath...)
	if parent == nil || parent.Kind != KindObject {
		return fmt.Errorf("target parent is not an object")
	}
	idx := -1
	for i, e := range parent.Entries {
		if e.Key == key {
			idx = i
			break
		}
	}
	if idx == -1 {
		return nil // already absent
	}
	e := parent.Entries[idx]

	// Determine full span to remove, including leading line indentation if on its own line.
	delStart := e.EntryStart
	lineStart := strings.LastIndexByte(d.Source[:delStart], '\n')
	if lineStart >= parent.Start {
		prefix := d.Source[lineStart+1 : delStart]
		if strings.TrimSpace(prefix) == "" {
			delStart = lineStart + 1
		}
	}

	delEnd := e.EntryEnd
	if e.CommaPos != -1 {
		delEnd = e.CommaPos + 1
	}
	// Consume trailing spaces/newline on that line if nothing else follows before newline.
	rest := d.Source[delEnd:parent.End]
	if nl := strings.IndexByte(rest, '\n'); nl != -1 && strings.TrimSpace(rest[:nl]) == "" {
		delEnd += nl + 1
	}

	newSrc := d.Source[:delStart] + d.Source[delEnd:]

	// If we deleted the last entry and the new last entry had a trailing comma, that's valid in JSONC,
	// AND if there is no trailing comma before '}' that's also valid. However, if we deleted the
	// previous entry that lacked nothing, wait: what if idx == len-1 and previous entry has a trailing comma?
	// Standard JSON dislikes trailing commas, so strip trailing comma on the new last entry if needed.
	docTmp, err := Parse(newSrc)
	if err != nil {
		return err
	}
	newParent := docTmp.Resolve(parentPath...)
	if newParent != nil && len(newParent.Entries) > 0 {
		last := newParent.Entries[len(newParent.Entries)-1]
		if last.CommaPos != -1 {
			newSrc = newSrc[:last.CommaPos] + newSrc[last.CommaPos+1:]
		}
	}
	return d.reparse(newSrc)
}

func (d *Document) reparse(newSrc string) error {
	parsed, err := Parse(newSrc)
	if err != nil {
		return fmt.Errorf("internal edit produced invalid JSONC: %w", err)
	}
	d.Source = parsed.Source
	d.Root = parsed.Root
	return nil
}

// MarshalPretty formats a Go value into indented JSON suitable for insertion.
func MarshalPretty(v any) (string, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func detectLineIndent(src string, pos int) string {
	if pos < 0 || pos > len(src) {
		return ""
	}
	nl := strings.LastIndexByte(src[:pos], '\n')
	start := nl + 1
	i := start
	for i < pos && (src[i] == ' ' || src[i] == '\t') {
		i++
	}
	return src[start:i]
}

func detectChildIndent(src string, obj *Node, outerIndent string) string {
	if len(obj.Entries) > 0 {
		ind := detectLineIndent(src, obj.Entries[0].EntryStart)
		if len(ind) > len(outerIndent) {
			return ind
		}
	}
	return outerIndent + "  "
}

func indentMultiline(val, baseIndent string) string {
	if !strings.Contains(val, "\n") || baseIndent == "" {
		return val
	}
	lines := strings.Split(val, "\n")
	for i := 1; i < len(lines); i++ {
		lines[i] = baseIndent + lines[i]
	}
	return strings.Join(lines, "\n")
}
