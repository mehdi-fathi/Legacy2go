package extract

import (
	"regexp"
	"strings"

	"legacy2go/inventory"
	"legacy2go/names"
)

func controllerOf(src, file string) (inventory.Controller, bool) {
	name, extends, _, body, ok := classInfo(src)
	if !ok {
		return inventory.Controller{}, false
	}
	if extends != "Controller" && !strings.Contains(file, "/Controllers/") && !strings.Contains(file, "/controllers/") {
		return inventory.Controller{}, false
	}
	if isModelBase(extends) {
		return inventory.Controller{}, false
	}
	c := inventory.Controller{Name: name, File: file, Methods: methods(body)}
	for i := range c.Methods {
		c.Methods[i].Notes = renderedNotes(methodBody(body, c.Methods[i].Name))
	}
	for _, needle := range []string{"DB::", "Http::", "Cache::", "Storage::", "Mail::", "Bus::", "Event::"} {
		if strings.Contains(body, needle) {
			c.Notes = append(c.Notes, "uses "+strings.TrimSuffix(needle, "::")+" facade: move that call into a service, job, or model query")
		}
	}
	return c, true
}

func formRequestOf(src, file string) (inventory.FormRequest, bool) {
	name, extends, _, body, ok := classInfo(src)
	if !ok || extends != "FormRequest" && !strings.Contains(file, "/Requests/") {
		return inventory.FormRequest{}, false
	}
	if extends != "FormRequest" && extends != "" && !strings.Contains(extends, "Request") {
		return inventory.FormRequest{}, false
	}
	fr := inventory.FormRequest{Name: name, File: file}
	rulesBody := methodBody(body, "rules")
	if rulesBody == "" {
		fr.Notes = append(fr.Notes, "rules() was not found")
		return fr, true
	}
	i := strings.Index(rulesBody, "[")
	if i < 0 {
		i = strings.Index(rulesBody, "array")
	}
	if i < 0 {
		fr.Notes = append(fr.Notes, "rules() is not a literal array")
		return fr, true
	}
	for _, pair := range phpStringMap(rulesBody[i:]) {
		field := inventory.Field{Name: pair[0]}
		val := pair[1]
		switch {
		case strings.HasPrefix(val, "array:"):
			field.Rules = splitPipes(strings.TrimPrefix(val, "array:"))
		case strings.HasPrefix(val, "raw:"):
			fr.Notes = append(fr.Notes, field.Name+": rule expression was not a string ("+strings.TrimPrefix(val, "raw:")+")")
		default:
			field.Rules = splitPipes(val)
		}
		if strings.Contains(pair[0], ".") || strings.Contains(pair[0], "*") {
			fr.Notes = append(fr.Notes, field.Name+": nested rule; model it as a nested struct or a list")
		}
		fr.Fields = append(fr.Fields, field)
	}
	return fr, true
}

func splitPipes(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, "|")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func jobOf(src, file string) (inventory.Job, bool) {
	name, _, impls, body, ok := classInfo(src)
	if !ok {
		return inventory.Job{}, false
	}
	inJobs := strings.Contains(file, "/Jobs/")
	queued := hasImpl(impls, "ShouldQueue") || strings.Contains(src, "ShouldQueue")
	if !inJobs && !queued {
		return inventory.Job{}, false
	}
	if strings.Contains(file, "/Controllers/") || strings.Contains(file, "/Models/") {
		return inventory.Job{}, false
	}
	job := inventory.Job{Name: name, File: file, Queued: queued, Properties: constructorProps(body)}
	if !queued {
		job.Notes = append(job.Notes, "class does not implement ShouldQueue; confirm it should still be a queued job")
	}
	return job, true
}

func constructorProps(body string) []inventory.Property {
	re := regexp.MustCompile(`function\s+__construct\s*\(`)
	m := re.FindStringIndex(body)
	if m == nil {
		return nil
	}
	c := &cursor{s: body, i: m[1] - 1}
	args, _, ok := c.readParen()
	if !ok {
		return nil
	}
	var out []inventory.Property
	for _, part := range splitTop(args) {
		part = strings.TrimSpace(part)
		if part == "" || !strings.Contains(part, "$") {
			continue
		}
		name := ""
		if i := strings.Index(part, "$"); i >= 0 {
			rest := part[i+1:]
			j := 0
			for j < len(rest) && isIdentByte(rest[j]) {
				j++
			}
			name = rest[:j]
		}
		typ := propType(part)
		if name == "" {
			continue
		}
		out = append(out, inventory.Property{Name: name, Type: typ})
	}
	return out
}

func propType(param string) string {
	param = strings.TrimSpace(param)
	param = regexp.MustCompile(`^(?:public|protected|private)\s+`).ReplaceAllString(param, "")
	param = regexp.MustCompile(`^readonly\s+`).ReplaceAllString(param, "")
	param = strings.TrimSpace(param)
	if i := strings.Index(param, "$"); i >= 0 {
		param = strings.TrimSpace(param[:i])
	}
	return shortType(param)
}

func classOnly(src, file, kind string) (inventory.Class, bool) {
	name, extends, impls, body, ok := classInfo(src)
	if !ok {
		return inventory.Class{}, false
	}
	cl := inventory.Class{
		Name:    name,
		File:    file,
		Extends: extends,
		Methods: methodNames(body),
	}
	switch kind {
	case "listener":
		if m := regexp.MustCompile(`function\s+handle\s*\(([^)]*)\)`).FindStringSubmatch(body); m != nil {
			parts := splitTop(m[1])
			if len(parts) > 0 {
				cl.Detail = propType(parts[0])
			}
		}
	case "command":
		if sig, ok := stringProp(body, "signature"); ok {
			cl.Detail = sig
		}
	case "middleware":
		if !strings.Contains(body, "function handle") && !strings.Contains(body, "function __invoke") {
			cl.Notes = append(cl.Notes, "no handle or __invoke method found")
		}
	}
	_ = impls
	return cl, true
}

func methods(body string) []inventory.Method {
	re := regexp.MustCompile(`function\s+([A-Za-z0-9_]+)\s*\(`)
	var out []inventory.Method
	seen := map[string]bool{}
	for _, m := range re.FindAllStringSubmatchIndex(body, -1) {
		name := body[m[2]:m[3]]
		if name == "__construct" || seen[name] {
			continue
		}
		prefixStart := m[0] - 40
		if prefixStart < 0 {
			prefixStart = 0
		}
		prefix := body[prefixStart:m[0]]
		if strings.Contains(prefix, "private") || strings.Contains(prefix, "protected") {
			continue
		}
		seen[name] = true
		c := &cursor{s: body, i: m[1] - 1}
		args, _, ok := c.readParen()
		method := inventory.Method{Name: name}
		if ok {
			for _, part := range splitTop(args) {
				part = strings.TrimSpace(part)
				if !strings.Contains(part, "$") {
					continue
				}
				pname := ""
				if i := strings.Index(part, "$"); i >= 0 {
					rest := part[i+1:]
					j := 0
					for j < len(rest) && isIdentByte(rest[j]) {
						j++
					}
					pname = rest[:j]
				}
				method.Params = append(method.Params, inventory.Param{Name: pname, Type: propType(part)})
			}
		}
		out = append(out, method)
	}
	return out
}

func methodNames(body string) []string {
	ms := methods(body)
	out := make([]string, 0, len(ms))
	for _, m := range ms {
		out = append(out, m.Name)
	}
	return out
}

func methodBody(body, name string) string {
	re := regexp.MustCompile(`function\s+` + name + `\s*\([^)]*\)\s*(?::\s*[^\{]+)?\{`)
	m := re.FindStringIndex(body)
	if m == nil {
		return ""
	}
	brace := strings.LastIndex(body[m[0]:m[1]], "{")
	if brace < 0 {
		return ""
	}
	c := &cursor{s: body, i: m[0] + brace}
	inner, _, ok := c.readBalanced('{', '}')
	if !ok {
		return ""
	}
	return inner
}

func renderedNotes(body string) []string {
	var notes []string
	for _, name := range matchCalls(body, `(?:view)\(\s*['"]([^'"]+)['"]`) {
		notes = append(notes, "renders Blade view "+name+"; port it to inertia.Render or a Laravel Go view")
	}
	for _, name := range matchCalls(body, `(?:Inertia::render|inertia)\(\s*['"]([^'"]+)['"]`) {
		notes = append(notes, "renders Inertia page "+name)
	}
	return notes
}

func matchCalls(body, pattern string) []string {
	re := regexp.MustCompile(pattern)
	var out []string
	seen := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(body, -1) {
		if seen[m[1]] {
			continue
		}
		seen[m[1]] = true
		out = append(out, m[1])
	}
	return out
}

func hasImpl(impls []string, name string) bool {
	for _, impl := range impls {
		if impl == name || strings.HasSuffix(impl, `\`+name) {
			return true
		}
	}
	return false
}

func aliases(src, file string) []inventory.Alias {
	re := regexp.MustCompile(`['"]([A-Za-z0-9_.:\-]+)['"]\s*=>\s*\\?([A-Za-z0-9_\\]+)::class`)
	var out []inventory.Alias
	for _, m := range re.FindAllStringSubmatch(src, -1) {
		out = append(out, inventory.Alias{Name: m[1], Class: names.ShortClass(m[2]), File: file})
	}
	return out
}
