package extract

import (
	"regexp"
	"strings"

	"legacy2go/inventory"
	"legacy2go/names"
)

var classHead = regexp.MustCompile(`(?m)^[ \t]*(?:abstract[ \t]+|final[ \t]+)?class[ \t]+([A-Za-z0-9_]+)(?:[ \t]+extends[ \t]+([A-Za-z0-9_\\]+))?(?:[ \t]+implements[ \t]+([^{]+))?`)

func classInfo(src string) (name, extends string, implements []string, body string, ok bool) {
	src = stripComments(src)
	m := classHead.FindStringSubmatchIndex(src)
	if m == nil {
		return "", "", nil, "", false
	}
	name = src[m[2]:m[3]]
	if m[4] >= 0 {
		extends = names.ShortClass(src[m[4]:m[5]])
	}
	if m[6] >= 0 {
		for _, part := range strings.Split(src[m[6]:m[7]], ",") {
			part = names.ShortClass(part)
			if part != "" {
				implements = append(implements, part)
			}
		}
	}
	brace := strings.Index(src[m[1]:], "{")
	if brace < 0 {
		return name, extends, implements, "", true
	}
	c := &cursor{s: src, i: m[1] + brace}
	inner, _, good := c.readBalanced('{', '}')
	if !good {
		return name, extends, implements, "", true
	}
	return name, extends, implements, inner, true
}

// Model reads one Eloquent model file. ok is false when the file is not a model.
func Model(src, file string) (inventory.Model, bool) {
	name, extends, _, body, ok := classInfo(src)
	inModels := strings.Contains(file, "/Models/")
	if !ok || (!isModelBase(extends) && !inModels) || extends == "Controller" || extends == "FormRequest" || extends == "Mailable" {
		return inventory.Model{}, false
	}
	m := inventory.Model{
		Name:       name,
		File:       file,
		Timestamps: !strings.Contains(body, "$timestamps") || !regexp.MustCompile(`\$timestamps\s*=\s*false`).MatchString(body),
	}
	if regexp.MustCompile(`\$timestamps\s*=\s*false`).MatchString(body) {
		m.Timestamps = false
	}
	if table, ok := stringProp(body, "table"); ok {
		m.Table = table
	}
	m.Table = names.ModelTable(name, m.Table)
	m.Fillable = listProp(body, "fillable")
	m.Hidden = listProp(body, "hidden")
	m.Casts = casts(body)
	m.SoftDeletes = strings.Contains(body, "SoftDeletes")
	m.Relations = relations(body)
	if regexp.MustCompile(`function\s+get[A-Z][A-Za-z0-9_]*Attribute\s*\(`).MatchString(body) || regexp.MustCompile(`function\s+set[A-Z][A-Za-z0-9_]*Attribute\s*\(`).MatchString(body) {
		m.Notes = append(m.Notes, "accessor or mutator: port it as a plain function or a derived field, not a hidden query")
	}
	if strings.Contains(body, "addGlobalScope") || regexp.MustCompile(`function\s+booted\s*\(`).MatchString(body) {
		m.Notes = append(m.Notes, "global scope: Laravel Go scopes are explicit query helpers, not applied automatically")
	}
	for _, rel := range m.Relations {
		if strings.HasPrefix(rel.Kind, "morph_") {
			m.Notes = append(m.Notes, "polymorphic relation "+rel.Method+": confirm the model tag name and key columns")
			break
		}
	}
	return m, true
}

func isModelBase(extends string) bool {
	switch extends {
	case "Model", "Authenticatable", "Pivot", "MorphPivot", "User":
		return true
	default:
		return false
	}
}

func stringProp(body, name string) (string, bool) {
	re := regexp.MustCompile(`\$` + name + `\s*=\s*('[^']*'|"[^"]*")`)
	m := re.FindStringSubmatch(body)
	if m == nil {
		return "", false
	}
	v, ok := firstString(m[1])
	return v, ok
}

func listProp(body, name string) []string {
	re := regexp.MustCompile(`(?s)\$` + name + `\s*=\s*(\[[^\]]*\])`)
	m := re.FindStringSubmatch(body)
	if m == nil {
		return nil
	}
	return phpStringList(m[1])
}

func casts(body string) []inventory.Cast {
	var raw string
	if m := regexp.MustCompile(`(?s)\$casts\s*=\s*(\[[^\]]*\])`).FindStringSubmatch(body); m != nil {
		raw = m[1]
	}
	if m := regexp.MustCompile(`(?s)function\s+casts\s*\([^)]*\)\s*(?::\s*[A-Za-z0-9_\\]+)?\s*\{(.*?)\}`).FindStringSubmatch(body); m != nil {
		if i := strings.Index(m[1], "["); i >= 0 {
			c := &cursor{s: m[1], i: i}
			if inner, _, ok := c.readBalanced('[', ']'); ok {
				raw = "[" + inner + "]"
			}
		}
	}
	if raw == "" {
		return nil
	}
	pairs := phpStringMap(raw)
	out := make([]inventory.Cast, 0, len(pairs))
	for _, pair := range pairs {
		typ := pair[1]
		typ = strings.TrimPrefix(typ, "array:")
		typ = strings.TrimPrefix(typ, "raw:")
		out = append(out, inventory.Cast{Column: pair[0], Type: typ})
	}
	return out
}

func relations(body string) []inventory.Relation {
	re := regexp.MustCompile(`function\s+([A-Za-z0-9_]+)\s*\([^)]*\)\s*(?::\s*[A-Za-z0-9_\\]+)?\s*\{`)
	var out []inventory.Relation
	for _, m := range re.FindAllStringSubmatchIndex(body, -1) {
		method := body[m[2]:m[3]]
		c := &cursor{s: body, i: m[1] - 1}
		inner, _, ok := c.readBalanced('{', '}')
		if !ok {
			continue
		}
		kind, related, fk, ok := relationCall(inner)
		if !ok {
			continue
		}
		out = append(out, inventory.Relation{
			Method:     method,
			Kind:       kind,
			Related:    related,
			ForeignKey: fk,
		})
	}
	return out
}

func relationCall(body string) (kind, related, foreignKey string, ok bool) {
	re := regexp.MustCompile(`\$this->(belongsTo|hasMany|hasOne|belongsToMany|hasManyThrough|hasOneThrough|morphTo|morphMany|morphOne|morphToMany|morphedByMany)\s*\(`)
	m := re.FindStringSubmatchIndex(body)
	if m == nil {
		return "", "", "", false
	}
	phpKind := body[m[2]:m[3]]
	c := &cursor{s: body, i: m[1] - 1}
	args, _, good := c.readParen()
	if !good {
		return "", "", "", false
	}
	parts := splitTop(args)
	if phpKind != "morphTo" && len(parts) > 0 {
		related = names.ShortClass(classFrom(parts[0]))
		if related == "" {
			if v, ok := firstString(parts[0]); ok {
				related = names.ShortClass(v)
			}
		}
	}
	if len(parts) > 1 {
		if v, ok := firstString(parts[1]); ok && phpKind != "morphMany" && phpKind != "morphOne" && phpKind != "morphToMany" && phpKind != "morphedByMany" {
			foreignKey = v
		}
	}
	return relationTag(phpKind), related, foreignKey, true
}

func relationTag(php string) string {
	switch php {
	case "belongsTo":
		return "belongs_to"
	case "hasMany":
		return "has_many"
	case "hasOne":
		return "has_one"
	case "belongsToMany":
		return "belongs_to_many"
	case "hasManyThrough":
		return "has_many_through"
	case "hasOneThrough":
		return "has_one_through"
	case "morphTo":
		return "morph_to"
	case "morphMany":
		return "morph_many"
	case "morphOne":
		return "morph_one"
	case "morphToMany":
		return "morph_to_many"
	case "morphedByMany":
		return "morphed_by_many"
	default:
		return php
	}
}
