// Package names converts Laravel PHP identifiers into the Go names Laravel Go expects.
package names

import (
	"strings"
	"unicode"
)

// Snake converts an exported Go name or a PHP class name into snake_case.
// Acronyms such as ID and URL stay one word: UserID becomes user_id.
func Snake(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	name = strings.ReplaceAll(name, "ID", "Id")
	name = strings.ReplaceAll(name, "URL", "Url")
	name = strings.ReplaceAll(name, "UUID", "Uuid")
	name = strings.ReplaceAll(name, "ULID", "Ulid")
	name = strings.ReplaceAll(name, "API", "Api")
	name = strings.ReplaceAll(name, "JSON", "Json")

	var b strings.Builder
	for i, r := range name {
		if r == '-' || r == ' ' {
			b.WriteByte('_')
			continue
		}
		if unicode.IsUpper(r) {
			if i > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(unicode.ToLower(r))
			continue
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// Camel converts snake_case into an exported Go name.
// The segments id, url, uuid, ulid, api, and json keep their usual Go spelling.
func Camel(snake string) string {
	parts := strings.Split(snake, "_")
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		switch strings.ToLower(p) {
		case "id":
			b.WriteString("ID")
		case "url":
			b.WriteString("URL")
		case "uuid":
			b.WriteString("UUID")
		case "ulid":
			b.WriteString("ULID")
		case "api":
			b.WriteString("API")
		case "json":
			b.WriteString("JSON")
		default:
			b.WriteString(strings.ToUpper(p[:1]))
			b.WriteString(p[1:])
		}
	}
	return b.String()
}

// Unexport returns the unexported form of an exported Go name.
func Unexport(exported string) string {
	if exported == "" {
		return ""
	}
	r := []rune(exported)
	r[0] = unicode.ToLower(r[0])
	return string(r)
}

// Plural applies a small English plural suitable for Laravel table names.
func Plural(word string) string {
	switch word {
	case "person":
		return "people"
	case "child":
		return "children"
	case "man":
		return "men"
	case "woman":
		return "women"
	}
	switch {
	case strings.HasSuffix(word, "s"), strings.HasSuffix(word, "x"), strings.HasSuffix(word, "z"), strings.HasSuffix(word, "ch"), strings.HasSuffix(word, "sh"):
		return word + "es"
	case strings.HasSuffix(word, "y") && len(word) > 1 && !isVowel(word[len(word)-2]):
		return word[:len(word)-1] + "ies"
	default:
		return word + "s"
	}
}

// Singular reverses Plural for the usual Laravel route parameter.
func Singular(word string) string {
	switch word {
	case "people":
		return "person"
	case "children":
		return "child"
	case "men":
		return "man"
	case "women":
		return "woman"
	}
	switch {
	case strings.HasSuffix(word, "ies") && len(word) > 3:
		return word[:len(word)-3] + "y"
	case strings.HasSuffix(word, "ses"), strings.HasSuffix(word, "xes"), strings.HasSuffix(word, "zes"), strings.HasSuffix(word, "ches"), strings.HasSuffix(word, "shes"):
		return word[:len(word)-2]
	case strings.HasSuffix(word, "s") && len(word) > 1:
		return word[:len(word)-1]
	default:
		return word
	}
}

// ShortClass returns the identifier after the last namespace separator.
func ShortClass(name string) string {
	name = strings.TrimSpace(name)
	name = strings.TrimPrefix(name, "\\")
	if i := strings.LastIndex(name, `\`); i >= 0 {
		name = name[i+1:]
	}
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	return name
}

// Resource is the handler package for a controller class: PostController becomes posts.
func Resource(controller string) string {
	base := ShortClass(controller)
	base = strings.TrimSuffix(base, "Controller")
	if base == "" {
		base = "home"
	}
	return strings.ReplaceAll(Plural(Snake(base)), "_", "")
}

// IsCRUD reports whether a controller method is one of Laravel's resource verbs.
func IsCRUD(action string) bool {
	switch action {
	case "index", "show", "create", "store", "edit", "update", "destroy":
		return true
	default:
		return false
	}
}

// HandlerPackage is the Laravel Go package that should own a controller action.
func HandlerPackage(controller, action string) string {
	base := Resource(controller)
	if IsCRUD(action) || action == "" || action == "__invoke" || action == "closure" {
		return base
	}
	return base + strings.ToLower(action)
}

// HandlerFunc is the exported Go function for a controller action.
func HandlerFunc(method, action string) string {
	switch action {
	case "__invoke":
		return "Show"
	}
	if IsCRUD(action) {
		return Camel(action)
	}
	switch strings.ToUpper(method) {
	case "POST":
		return "Store"
	case "PUT", "PATCH":
		return "Update"
	case "DELETE":
		return "Destroy"
	default:
		return "Show"
	}
}

// ModelTable is Laravel's default table for a model class.
func ModelTable(class, explicit string) string {
	if strings.TrimSpace(explicit) != "" {
		return explicit
	}
	return Plural(Snake(ShortClass(class)))
}

func isVowel(b byte) bool {
	switch b {
	case 'a', 'e', 'i', 'o', 'u':
		return true
	default:
		return false
	}
}
