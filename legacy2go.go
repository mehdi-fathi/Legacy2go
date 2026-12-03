// Package legacy2go scans a Laravel PHP application and writes a Laravel Go skeleton.
package legacy2go

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"legacy2go/emit"
	"legacy2go/extract"
	"legacy2go/inventory"
	"legacy2go/plan"
	"legacy2go/report"
)

// Scan reads a Laravel application into an inventory.
func Scan(root string) (*inventory.Project, error) {
	return extract.Load(root)
}

// Build classifies a scanned application. module is the Laravel Go module path, usually "app".
func Build(p *inventory.Project, module string) *plan.Plan {
	return plan.Build(p, module)
}

// Write saves the Markdown plan, JSON inventory, and generated Go under dir.
func Write(dir string, pl *plan.Plan) error {
	if pl == nil || pl.Project == nil {
		return fmt.Errorf("missing plan")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(dir, "inventory.json"), pl.Project); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(dir, "plan.json"), pl.Items); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(dir, "queue.json"), pl.Queue()); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "MIGRATION.md"), []byte(report.Markdown(pl)), 0o644); err != nil {
		return err
	}
	files, err := emit.Files(pl)
	if err != nil {
		return err
	}
	for _, file := range files {
		path := filepath.Join(dir, filepath.FromSlash(file.Path))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, file.Body, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o644)
}
