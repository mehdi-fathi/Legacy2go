package plan

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"legacy2go/inventory"
	"legacy2go/names"
)

// Queue returns the plan in the order an agent should port it.
func (pl *Plan) Queue() []Item {
	if pl == nil {
		return nil
	}
	items := append([]Item(nil), pl.Items...)
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Phase != items[j].Phase {
			return items[i].Phase < items[j].Phase
		}
		return items[i].ID < items[j].ID
	})
	return items
}

func finalize(pl *Plan) {
	for i := range pl.Items {
		pl.Items[i].Phase = phase(pl.Items[i].Area)
		pl.Items[i].ID = pl.Items[i].Area + ":" + pl.Items[i].Name
		if src := pl.Items[i].Source; src != "" && pl.Items[i].Area != "config" && !filepath.IsAbs(src) {
			pl.Items[i].ID += ":" + src
		}
	}
	for i := range pl.Items {
		pl.Items[i].DependsOn = depends(pl, pl.Items[i])
		pl.Items[i].SourceText = loadSource(pl.Project, pl.Items[i])
	}
}

func phase(area string) int {
	switch area {
	case "application", "packages":
		return 0
	case "migrations":
		return 1
	case "models", "enums":
		return 2
	case "seeders", "factories":
		return 3
	case "validation":
		return 4
	case "routes":
		return 5
	case "handlers", "middleware", "policies":
		return 6
	case "jobs", "mail", "events", "listeners", "notifications", "observers":
		return 7
	case "commands":
		return 8
	case "views", "config":
		return 9
	default:
		return 10
	}
}

func depends(pl *Plan, item Item) []string {
	p := pl.Project
	switch item.Area {
	case "models":
		model := p.ModelByName(item.Name)
		if model == nil {
			return nil
		}
		return idsFor(pl, func(other Item) bool {
			if other.Area != "migrations" {
				return false
			}
			for _, mig := range p.Migrations {
				if mig.Name != other.Name {
					continue
				}
				for _, change := range mig.Changes {
					if change.Table == model.Table {
						return true
					}
				}
			}
			return false
		})
	case "handlers":
		ctrlName, methodName, ok := strings.Cut(item.Name, "@")
		if !ok {
			return nil
		}
		var ids []string
		if model := strings.TrimSuffix(ctrlName, "Controller"); p.ModelByName(model) != nil {
			ids = append(ids, idsFor(pl, func(other Item) bool {
				return other.Area == "models" && other.Name == model
			})...)
		}
		if ctrl := controller(p, ctrlName); ctrl != nil {
			if method := methodNamed(ctrl, methodName); method != nil {
				for _, param := range method.Params {
					if fr := p.FormRequestByName(param.Type); fr != nil {
						ids = append(ids, idsFor(pl, func(other Item) bool {
							return other.Area == "validation" && other.Name == fr.Name
						})...)
					}
				}
			}
		}
		return unique(ids)
	case "jobs":
		var ids []string
		for _, job := range p.Jobs {
			if job.Name != item.Name {
				continue
			}
			for _, prop := range job.Properties {
				if p.ModelByName(prop.Type) == nil {
					continue
				}
				ids = append(ids, idsFor(pl, func(other Item) bool {
					return other.Area == "models" && other.Name == prop.Type
				})...)
			}
		}
		return unique(ids)
	case "listeners":
		for _, ln := range p.Listeners {
			if ln.Name != item.Name || ln.Detail == "" {
				continue
			}
			return idsFor(pl, func(other Item) bool {
				return other.Area == "events" && other.Name == ln.Detail
			})
		}
	}
	return nil
}

func idsFor(pl *Plan, match func(Item) bool) []string {
	var ids []string
	for _, item := range pl.Items {
		if item.ID != "" && match(item) {
			ids = append(ids, item.ID)
		}
	}
	return ids
}

func controller(p *inventory.Project, name string) *inventory.Controller {
	name = names.ShortClass(name)
	for i := range p.Controllers {
		if p.Controllers[i].Name == name {
			return &p.Controllers[i]
		}
	}
	return nil
}

func methodNamed(c *inventory.Controller, name string) *inventory.Method {
	for i := range c.Methods {
		if c.Methods[i].Name == name {
			return &c.Methods[i]
		}
	}
	return nil
}

func unique(ids []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, id := range ids {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

func loadSource(p *inventory.Project, item Item) string {
	switch item.Area {
	case "application", "packages", "config":
		return ""
	}
	if item.Source == "" || item.Source == p.Root || filepath.IsAbs(item.Source) {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(p.Root, filepath.FromSlash(item.Source)))
	if err != nil {
		return ""
	}
	text := string(b)
	if line := lineOf(p, item); line > 0 && len(text) > 4000 {
		lines := strings.Split(text, "\n")
		start := line - 30
		if start < 1 {
			start = 1
		}
		end := line + 30
		if end > len(lines) {
			end = len(lines)
		}
		text = strings.Join(lines[start-1:end], "\n")
	}
	const max = 8000
	if len(text) > max {
		text = text[:max] + "\n…"
	}
	return text
}

func lineOf(p *inventory.Project, item Item) int {
	if item.Area != "routes" {
		return 0
	}
	for _, route := range p.Routes {
		if route.File == item.Source && route.Method+" "+route.URI == item.Name {
			return route.Line
		}
	}
	return 0
}
