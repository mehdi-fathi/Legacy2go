// Package report renders a migration plan as Markdown.
package report

import (
	"fmt"
	"strings"

	"legacy2go/plan"
)

// Markdown is the human-readable plan written next to the generated Go.
func Markdown(pl *plan.Plan) string {
	var b strings.Builder
	p := pl.Project
	b.WriteString("# Migration plan\n\n")
	if p.Name != "" {
		b.WriteString("Source: `" + p.Name + "`\n\n")
	}
	if p.Laravel != "" || p.PHP != "" {
		fmt.Fprintf(&b, "Laravel `%s`, PHP `%s`.\n\n", p.Laravel, p.PHP)
	}
	b.WriteString("Generated Go under `generated/` is a skeleton for a Laravel Go app whose module path is `" + pl.Module + "`. Handler and job bodies are not a port of the PHP. Closures, Blade, Livewire, Filament, and package behavior are listed as manual.\n\n")
	b.WriteString("Create the Laravel Go app with `laravel new`, copy `generated/` into it, then replace every stub. `queue.json` is the ordered work list for an agent: each item has the PHP source to port and the items it depends on. Read `AGENTS.md` in the legacy2go repo before writing Laravel Go, and check the docs bundled with the installed `go.laravel.com` version before using a framework API.\n\n")

	counts := map[string]int{}
	for _, item := range pl.Items {
		counts[item.Status]++
	}
	fmt.Fprintf(&b, "- generate: %d\n- review: %d\n- manual: %d\n\n", counts[plan.Generate], counts[plan.Review], counts[plan.Manual])

	areas := []string{}
	seen := map[string]bool{}
	for _, item := range pl.Items {
		if seen[item.Area] {
			continue
		}
		seen[item.Area] = true
		areas = append(areas, item.Area)
	}
	for _, area := range areas {
		b.WriteString("## " + area + "\n\n")
		for _, item := range pl.Items {
			if item.Area != area {
				continue
			}
			fmt.Fprintf(&b, "- **%s** `%s`", item.Status, item.Name)
			if item.Target != "" {
				b.WriteString(" → `" + item.Target + "`")
			}
			b.WriteString("\n")
			if item.Summary != "" {
				b.WriteString("  " + item.Summary + "\n")
			}
			if item.Source != "" {
				b.WriteString("  source: `" + item.Source + "`\n")
			}
			for _, note := range item.Notes {
				b.WriteString("  - " + note + "\n")
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}
