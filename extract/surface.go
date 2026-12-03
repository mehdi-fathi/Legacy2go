package extract

import (
	"path/filepath"
	"regexp"
	"strings"

	"legacy2go/inventory"
)

func isBlade(rel string) bool {
	return strings.HasPrefix(rel, "resources/views/") && (strings.HasSuffix(rel, ".blade.php") || strings.HasSuffix(rel, ".php"))
}

func isPage(rel string) bool {
	lower := strings.ToLower(rel)
	if !strings.Contains(lower, "/pages/") {
		return false
	}
	if !strings.HasPrefix(rel, "resources/") {
		return false
	}
	switch strings.ToLower(filepath.Ext(rel)) {
	case ".vue", ".tsx", ".jsx", ".svelte":
		return true
	default:
		return false
	}
}

// ViewRef names a Blade template or a frontend page.
func ViewRef(rel string) inventory.View {
	if isPage(rel) {
		lower := strings.ToLower(rel)
		i := strings.Index(lower, "/pages/")
		name := rel[i+len("/pages/"):]
		name = strings.TrimSuffix(name, filepath.Ext(name))
		return inventory.View{Name: name, File: rel, Kind: "inertia"}
	}
	name := strings.TrimPrefix(rel, "resources/views/")
	name = strings.TrimSuffix(name, ".blade.php")
	name = strings.TrimSuffix(name, ".php")
	name = strings.ReplaceAll(name, "/", ".")
	return inventory.View{Name: name, File: rel, Kind: "blade"}
}

func envKeys(text string) []string {
	var keys []string
	seen := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, _, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		keys = append(keys, key)
	}
	return keys
}

func configFile(src, file string) inventory.Config {
	re := regexp.MustCompile(`(?m)^[ \t]{0,8}['"]([A-Za-z0-9_.-]+)['"][ \t]*=>`)
	cfg := inventory.Config{File: file}
	seen := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(src, -1) {
		if seen[m[1]] || len(cfg.Keys) >= 50 {
			continue
		}
		seen[m[1]] = true
		cfg.Keys = append(cfg.Keys, m[1])
	}
	return cfg
}

func enumOf(src, file string) (inventory.Class, bool) {
	re := regexp.MustCompile(`(?m)^[ \t]*enum[ \t]+([A-Za-z0-9_]+)`)
	m := re.FindStringSubmatch(src)
	if m == nil {
		return inventory.Class{}, false
	}
	cases := regexp.MustCompile(`(?m)^[ \t]*case[ \t]+([A-Za-z0-9_]+)`).FindAllStringSubmatch(src, -1)
	var names []string
	for _, c := range cases {
		names = append(names, c[1])
	}
	return inventory.Class{Name: m[1], File: file, Detail: strings.Join(names, ", ")}, true
}
