package extract

import (
	"strings"

	"legacy2go/inventory"
	"legacy2go/names"
)

// Routes reads web.php, api.php, and similar route files.
func Routes(src, file, kind string) []inventory.Route {
	src = stripComments(src)
	c := &cursor{s: src}
	return c.routeBlock(file, kind, nil, "", "", "")
}

func (c *cursor) routeBlock(file, kind string, mw []string, prefix, namePrefix, controller string) []inventory.Route {
	var out []inventory.Route
	for c.i < len(c.s) {
		j := strings.Index(c.s[c.i:], "Route::")
		b := strings.Index(c.s[c.i:], "Broadcast::channel")
		if j < 0 && b < 0 {
			break
		}
		if b >= 0 && (j < 0 || b < j) {
			c.i += b
			if !boundary(c.s, c.i) {
				c.i++
				continue
			}
			out = append(out, c.parseChannel(file)...)
			continue
		}
		c.i += j
		if !boundary(c.s, c.i) {
			c.i++
			continue
		}
		out = append(out, c.parseRouteStatement(file, kind, mw, prefix, namePrefix, controller)...)
	}
	return out
}

func boundary(s string, i int) bool {
	if i == 0 {
		return true
	}
	prev := s[i-1]
	return prev == '\\' || !isIdentByte(prev)
}

func isIdentByte(ch byte) bool {
	return ch == '_' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9'
}

func (c *cursor) parseRouteStatement(file, kind string, mw []string, prefix, namePrefix, controller string) []inventory.Route {
	line := c.line()
	c.i += len("Route::")
	verb := c.readIdent()
	if c.peek() != '(' {
		return nil
	}
	args, _, ok := c.readParen()
	if !ok {
		return nil
	}

	switch verb {
	case "get", "post", "put", "patch", "delete", "options", "any", "match", "view", "redirect", "resource", "apiResource":
		chain := c.readChain()
		if verb == "resource" || verb == "apiResource" {
			return expandResource(file, kind, line, verb == "apiResource", args, chain, mw, prefix, namePrefix, controller)
		}
		return []inventory.Route{buildRoute(file, kind, line, verb, args, chain, mw, prefix, namePrefix, controller)}
	default:
		gmw := append([]string{}, mw...)
		gprefix, gname, gctrl := prefix, namePrefix, controller
		gmw, gprefix, gname, gctrl = applyGroup(gmw, gprefix, gname, gctrl, verb, args)
		for {
			c.skip()
			if c.i+1 >= len(c.s) || c.s[c.i] != '-' || c.s[c.i+1] != '>' {
				break
			}
			method, margs, argAt, ok := c.readArrow()
			if !ok {
				break
			}
			if method == "group" {
				body, bodyAt, ok := functionBodyAt(c.s, argAt, margs)
				var nested []inventory.Route
				if ok {
					inner := &cursor{s: c.s, i: bodyAt}
					end := bodyAt + len(body)
					saved := c.s
					inner.s = saved
					nested = inner.routeBlockRange(end, file, kind, gmw, gprefix, gname, gctrl)
					c.i = inner.i
				}
				c.skip()
				if c.peek() == ';' {
					c.i++
				}
				return nested
			}
			gmw, gprefix, gname, gctrl = applyGroup(gmw, gprefix, gname, gctrl, method, margs)
		}
		c.skipStatement()
		return nil
	}
}

func (c *cursor) routeBlockRange(end int, file, kind string, mw []string, prefix, namePrefix, controller string) []inventory.Route {
	var out []inventory.Route
	for c.i < end && c.i < len(c.s) {
		rest := c.s[c.i:end]
		j := strings.Index(rest, "Route::")
		if j < 0 {
			c.i = end
			break
		}
		c.i += j
		if !boundary(c.s, c.i) {
			c.i++
			continue
		}
		out = append(out, c.parseRouteStatement(file, kind, mw, prefix, namePrefix, controller)...)
	}
	return out
}

type chain struct {
	name       string
	middleware []string
	only       []string
	except     []string
}

func (c *cursor) readChain() chain {
	var ch chain
	for {
		c.skip()
		if c.i+1 >= len(c.s) || c.s[c.i] != '-' || c.s[c.i+1] != '>' {
			break
		}
		method, args, _, ok := c.readArrow()
		if !ok {
			break
		}
		switch method {
		case "name":
			if v, ok := firstString(args); ok {
				ch.name = v
			}
		case "middleware":
			ch.middleware = append(ch.middleware, stringsFrom(args)...)
		case "only":
			ch.only = stringsFrom(args)
		case "except":
			ch.except = stringsFrom(args)
		}
		c.skip()
		if c.peek() == ';' {
			c.i++
			break
		}
	}
	return ch
}

func (c *cursor) readArrow() (method, args string, argAt int, ok bool) {
	c.skip()
	if c.i+1 >= len(c.s) || c.s[c.i] != '-' || c.s[c.i+1] != '>' {
		return "", "", 0, false
	}
	c.i += 2
	method = c.readIdent()
	if c.peek() != '(' {
		return method, "", 0, false
	}
	args, argAt, ok = c.readParen()
	return method, args, argAt, ok
}

func (c *cursor) skipStatement() {
	depth := 0
	for c.i < len(c.s) {
		if c.s[c.i] == '\'' || c.s[c.i] == '"' {
			c.i = stringEnd(c.s, c.i)
			continue
		}
		switch c.s[c.i] {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ';':
			if depth == 0 {
				c.i++
				return
			}
		}
		c.i++
	}
}

func applyGroup(mw []string, prefix, name, controller, method, args string) ([]string, string, string, string) {
	switch method {
	case "middleware":
		mw = append(mw, stringsFrom(args)...)
	case "prefix":
		if v, ok := firstString(args); ok {
			prefix = joinURI(prefix, v)
		}
	case "name":
		if v, ok := firstString(args); ok {
			name += v
		}
	case "controller":
		if cls := classFrom(args); cls != "" {
			controller = cls
		}
	}
	return mw, prefix, name, controller
}

func buildRoute(file, kind string, line int, verb, args string, ch chain, mw []string, prefix, namePrefix, controller string) inventory.Route {
	parts := splitTop(args)
	method := strings.ToUpper(verb)
	uri := ""
	actionSrc := ""
	switch verb {
	case "match":
		if len(parts) > 0 {
			methods := stringsFrom(parts[0])
			if len(methods) == 1 {
				method = strings.ToUpper(methods[0])
			} else if len(methods) > 1 {
				method = strings.ToUpper(strings.Join(methods, "|"))
			}
		}
		if len(parts) > 1 {
			uri, _ = firstString(parts[1])
		}
		if len(parts) > 2 {
			actionSrc = parts[2]
		}
	case "view", "redirect":
		if len(parts) > 0 {
			uri, _ = firstString(parts[0])
		}
		actionSrc = verb
	default:
		if len(parts) > 0 {
			uri, _ = firstString(parts[0])
		}
		if len(parts) > 1 {
			actionSrc = parts[1]
		}
	}
	act := parseAction(actionSrc, controller)
	if verb == "view" || verb == "redirect" {
		act = action{raw: verb}
	}
	mw = append(append([]string{}, mw...), ch.middleware...)
	return inventory.Route{
		File:       file,
		Line:       line,
		Kind:       kind,
		Method:     method,
		URI:        joinURI(prefix, uri),
		Action:     act.raw,
		Controller: act.controller,
		Handler:    act.method,
		Name:       namePrefix + ch.name,
		Middleware: mw,
	}
}

type action struct {
	controller string
	method     string
	raw        string
}

func parseAction(src, groupController string) action {
	src = strings.TrimSpace(src)
	if src == "" {
		if groupController != "" {
			return action{controller: groupController, method: "__invoke", raw: groupController + "@__invoke"}
		}
		return action{}
	}
	if strings.Contains(src, "function") || strings.HasPrefix(src, "fn") || strings.HasPrefix(src, "fn(") {
		return action{raw: "closure", method: "closure"}
	}
	if v, ok := firstString(src); ok && !strings.Contains(src, "::") && !strings.Contains(src, "@") && !strings.Contains(src, "[") {
		ctrl := groupController
		return action{controller: ctrl, method: v, raw: joinAction(ctrl, v)}
	}
	if cls, method, ok := arrayAction(src); ok {
		if method == "" {
			method = "__invoke"
		}
		return action{controller: cls, method: method, raw: cls + "@" + method}
	}
	if v, ok := firstString(src); ok {
		if a, b, ok := strings.Cut(v, "@"); ok {
			return action{controller: a, method: b, raw: a + "@" + b}
		}
	}
	if cls := classFrom(src); cls != "" {
		return action{controller: cls, method: "__invoke", raw: cls + "@__invoke"}
	}
	return action{raw: src}
}

func arrayAction(src string) (class, method string, ok bool) {
	src = strings.TrimSpace(src)
	if !strings.HasPrefix(src, "[") {
		return "", "", false
	}
	inner := strings.TrimSuffix(strings.TrimPrefix(src, "["), "]")
	parts := splitTop(inner)
	if len(parts) == 0 {
		return "", "", false
	}
	class = classFrom(parts[0])
	if class == "" {
		return "", "", false
	}
	if len(parts) > 1 {
		method, _ = firstString(parts[1])
	}
	return class, method, true
}

func classFrom(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, "::class")
	s = strings.TrimPrefix(s, "\\")
	if s == "" || strings.ContainsAny(s, " \t()[]'\",") {
		if i := strings.Index(s, "::class"); i > 0 {
			return strings.Trim(strings.TrimPrefix(s[:i], "\\"), "\\")
		}
		return ""
	}
	if strings.Contains(s, `\`) || isIdentString(s) {
		return s
	}
	return ""
}

func isIdentString(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch == '_' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || (i > 0 && ch >= '0' && ch <= '9') {
			continue
		}
		return false
	}
	return true
}

func joinAction(ctrl, method string) string {
	if ctrl == "" {
		return method
	}
	return ctrl + "@" + method
}

func expandResource(file, kind string, line int, api bool, args string, ch chain, mw []string, prefix, namePrefix, controller string) []inventory.Route {
	parts := splitTop(args)
	if len(parts) == 0 {
		return nil
	}
	resource, _ := firstString(parts[0])
	ctrl := controller
	if len(parts) > 1 {
		if cls := classFrom(parts[1]); cls != "" {
			ctrl = cls
		}
	}
	segment := resource
	if i := strings.LastIndex(segment, "/"); i >= 0 {
		segment = segment[i+1:]
	}
	if i := strings.LastIndex(segment, "."); i >= 0 {
		segment = segment[i+1:]
	}
	param := names.Singular(segment)
	base := joinURI(prefix, strings.ReplaceAll(resource, ".", "/"))
	nameRoot := namePrefix
	if ch.name != "" {
		nameRoot += ch.name
	} else {
		nameRoot += strings.ReplaceAll(resource, "/", ".")
	}
	if !strings.HasSuffix(nameRoot, ".") {
		nameRoot += "."
	}
	type spec struct {
		action string
		method string
		suffix string
	}
	var specs []spec
	if api {
		specs = []spec{
			{"index", "GET", ""},
			{"store", "POST", ""},
			{"show", "GET", "/{" + param + "}"},
			{"update", "PUT", "/{" + param + "}"},
			{"update", "PATCH", "/{" + param + "}"},
			{"destroy", "DELETE", "/{" + param + "}"},
		}
	} else {
		specs = []spec{
			{"index", "GET", ""},
			{"create", "GET", "/create"},
			{"store", "POST", ""},
			{"show", "GET", "/{" + param + "}"},
			{"edit", "GET", "/{" + param + "}/edit"},
			{"update", "PUT", "/{" + param + "}"},
			{"update", "PATCH", "/{" + param + "}"},
			{"destroy", "DELETE", "/{" + param + "}"},
		}
	}
	mw = append(append([]string{}, mw...), ch.middleware...)
	var out []inventory.Route
	for _, sp := range specs {
		if len(ch.only) > 0 && !contains(ch.only, sp.action) {
			continue
		}
		if contains(ch.except, sp.action) {
			continue
		}
		uri := strings.TrimSuffix(base, "/") + sp.suffix
		if uri == "" {
			uri = "/"
		}
		out = append(out, inventory.Route{
			File:       file,
			Line:       line,
			Kind:       kind,
			Method:     sp.method,
			URI:        uri,
			Action:     joinAction(ctrl, sp.action),
			Controller: ctrl,
			Handler:    sp.action,
			Name:       nameRoot + sp.action,
			Middleware: append([]string{}, mw...),
		})
	}
	return out
}

func contains(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

func joinURI(prefix, uri string) string {
	prefix = strings.Trim(prefix, "/")
	uri = strings.Trim(uri, "/")
	switch {
	case prefix == "" && uri == "":
		return "/"
	case prefix == "":
		return "/" + uri
	case uri == "":
		return "/" + prefix
	default:
		return "/" + prefix + "/" + uri
	}
}

func functionBodyAt(full string, argAt int, args string) (body string, start int, ok bool) {
	rel := strings.Index(args, "{")
	if rel < 0 {
		return "", 0, false
	}
	c := &cursor{s: full, i: argAt + rel}
	inner, _, ok := c.readBalanced('{', '}')
	if !ok {
		return "", 0, false
	}
	return inner, argAt + rel + 1, true
}

func (c *cursor) parseChannel(file string) []inventory.Route {
	line := c.line()
	c.i += len("Broadcast::channel")
	if c.peek() != '(' {
		return nil
	}
	args, _, ok := c.readParen()
	if !ok {
		return nil
	}
	c.skip()
	if c.peek() == ';' {
		c.i++
	}
	parts := splitTop(args)
	uri := ""
	if len(parts) > 0 {
		uri, _ = firstString(parts[0])
	}
	act := action{raw: "closure", method: "closure"}
	if len(parts) > 1 {
		act = parseAction(parts[1], "")
	}
	return []inventory.Route{{
		File:       file,
		Line:       line,
		Kind:       "channel",
		Method:     "CHANNEL",
		URI:        uri,
		Action:     act.raw,
		Controller: act.controller,
		Handler:    act.method,
	}}
}
