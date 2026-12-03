package extract

import "strings"

// stripComments removes PHP comments while keeping newlines, so later line numbers stay close.
func stripComments(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	i := 0
	for i < len(src) {
		if src[i] == '\'' || src[i] == '"' {
			n := stringEnd(src, i)
			b.WriteString(src[i:n])
			i = n
			continue
		}
		if strings.HasPrefix(src[i:], "//") || (src[i] == '#' && (i == 0 || src[i-1] == '\n')) {
			for i < len(src) && src[i] != '\n' {
				i++
			}
			continue
		}
		if strings.HasPrefix(src[i:], "/*") {
			i += 2
			for i < len(src) && !strings.HasPrefix(src[i:], "*/") {
				if src[i] == '\n' {
					b.WriteByte('\n')
				}
				i++
			}
			if strings.HasPrefix(src[i:], "*/") {
				i += 2
			}
			continue
		}
		b.WriteByte(src[i])
		i++
	}
	return b.String()
}

func stringEnd(s string, i int) int {
	q := s[i]
	i++
	for i < len(s) {
		if s[i] == '\\' && i+1 < len(s) {
			i += 2
			continue
		}
		if s[i] == q {
			return i + 1
		}
		i++
	}
	return len(s)
}

type cursor struct {
	s string
	i int
}

func (c *cursor) skip() {
	for c.i < len(c.s) {
		switch c.s[c.i] {
		case ' ', '\n', '\t', '\r':
			c.i++
		default:
			return
		}
	}
}

func (c *cursor) peek() byte {
	c.skip()
	if c.i >= len(c.s) {
		return 0
	}
	return c.s[c.i]
}

func (c *cursor) readIdent() string {
	c.skip()
	start := c.i
	for c.i < len(c.s) {
		ch := c.s[c.i]
		if ch == '_' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || (c.i > start && ch >= '0' && ch <= '9') {
			c.i++
			continue
		}
		break
	}
	return c.s[start:c.i]
}

func (c *cursor) line() int {
	return strings.Count(c.s[:c.i], "\n") + 1
}

// readBalanced reads a (), [], or {} group. c.i must point at the opener.
func (c *cursor) readBalanced(open, close byte) (inner string, start int, ok bool) {
	c.skip()
	if c.i >= len(c.s) || c.s[c.i] != open {
		return "", c.i, false
	}
	start = c.i + 1
	depth := 0
	j := c.i
	for j < len(c.s) {
		if c.s[j] == '\'' || c.s[j] == '"' {
			j = stringEnd(c.s, j)
			continue
		}
		switch c.s[j] {
		case open:
			depth++
		case close:
			depth--
			if depth == 0 {
				inner = c.s[start:j]
				c.i = j + 1
				return inner, start, true
			}
		}
		j++
	}
	return "", start, false
}

func (c *cursor) readParen() (string, int, bool) {
	return c.readBalanced('(', ')')
}

func splitTop(s string) []string {
	var parts []string
	start := 0
	depthP, depthB, depthC := 0, 0, 0
	i := 0
	for i < len(s) {
		if s[i] == '\'' || s[i] == '"' {
			i = stringEnd(s, i)
			continue
		}
		switch s[i] {
		case '(':
			depthP++
		case ')':
			if depthP > 0 {
				depthP--
			}
		case '[':
			depthB++
		case ']':
			if depthB > 0 {
				depthB--
			}
		case '{':
			depthC++
		case '}':
			if depthC > 0 {
				depthC--
			}
		case ',':
			if depthP == 0 && depthB == 0 && depthC == 0 {
				parts = append(parts, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
		i++
	}
	if tail := strings.TrimSpace(s[start:]); tail != "" {
		parts = append(parts, tail)
	}
	return parts
}

func firstString(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", false
	}
	if s[0] == '\'' || s[0] == '"' {
		end := stringEnd(s, 0)
		return unescape(s[1 : end-1]), true
	}
	return "", false
}

func unescape(s string) string {
	s = strings.ReplaceAll(s, `\'`, `'`)
	s = strings.ReplaceAll(s, `\"`, `"`)
	s = strings.ReplaceAll(s, `\\`, `\`)
	return s
}

func stringsFrom(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	if s[0] == '\'' || s[0] == '"' {
		if v, ok := firstString(s); ok {
			return []string{v}
		}
	}
	if s[0] == '[' {
		inner := s[1:]
		if i := strings.LastIndex(inner, "]"); i >= 0 {
			inner = inner[:i]
		}
		var out []string
		for _, part := range splitTop(inner) {
			if v, ok := firstString(part); ok {
				out = append(out, v)
			}
		}
		return out
	}
	return nil
}

func phpStringMap(body string) [][2]string {
	body = strings.TrimSpace(body)
	if strings.HasPrefix(body, "array") {
		body = strings.TrimSpace(strings.TrimPrefix(body, "array"))
	}
	if body == "" || (body[0] != '[' && body[0] != '(') {
		return nil
	}
	open, close := byte('['), byte(']')
	if body[0] == '(' {
		open, close = '(', ')'
	}
	c := &cursor{s: body}
	inner, _, ok := c.readBalanced(open, close)
	if !ok {
		return nil
	}
	var out [][2]string
	for _, part := range splitTop(inner) {
		key, val, ok := strings.Cut(part, "=>")
		if !ok {
			continue
		}
		k, ok := firstString(strings.TrimSpace(key))
		if !ok {
			continue
		}
		val = strings.TrimSpace(val)
		if v, ok := firstString(val); ok {
			out = append(out, [2]string{k, v})
			continue
		}
		if strings.HasPrefix(val, "[") || strings.HasPrefix(val, "array") {
			out = append(out, [2]string{k, "array:" + flattenRules(val)})
			continue
		}
		out = append(out, [2]string{k, "raw:" + val})
	}
	return out
}

func phpStringList(body string) []string {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil
	}
	if body[0] != '[' {
		return nil
	}
	c := &cursor{s: body}
	inner, _, ok := c.readBalanced('[', ']')
	if !ok {
		return nil
	}
	var out []string
	for _, part := range splitTop(inner) {
		if v, ok := firstString(part); ok {
			out = append(out, v)
		}
	}
	return out
}

func flattenRules(val string) string {
	parts := stringsFrom(val)
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, "|")
}

func shortType(t string) string {
	t = strings.TrimSpace(t)
	t = strings.TrimPrefix(t, "?")
	t = strings.TrimPrefix(t, "\\")
	if i := strings.LastIndex(t, `\`); i >= 0 {
		t = t[i+1:]
	}
	if i := strings.Index(t, "|"); i >= 0 {
		t = t[:i]
	}
	return t
}
