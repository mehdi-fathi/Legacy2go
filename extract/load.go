// Package extract reads a Laravel PHP tree into an inventory.
package extract

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"legacy2go/inventory"
)

// Load walks a Laravel application and returns the pieces a port can see statically.
func Load(root string) (*inventory.Project, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("laravel path is not a directory")
	}
	if !isLaravel(root) {
		return nil, errors.New("not a Laravel application: expected artisan or laravel/framework in composer.json")
	}

	p := &inventory.Project{Root: root}
	readComposer(root, p)

	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && skipRel(root, path) {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if isPage(rel) || rel == ".env.example" || strings.HasSuffix(d.Name(), ".php") {
			text, err := os.ReadFile(path)
			if err != nil {
				p.Warnings = append(p.Warnings, rel+": "+err.Error())
				return nil
			}
			absorb(p, rel, string(text))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(p.Routes, func(i, j int) bool {
		if p.Routes[i].File == p.Routes[j].File {
			return p.Routes[i].Line < p.Routes[j].Line
		}
		return p.Routes[i].File < p.Routes[j].File
	})
	sort.Slice(p.Models, func(i, j int) bool { return p.Models[i].Name < p.Models[j].Name })
	sort.Slice(p.Migrations, func(i, j int) bool { return p.Migrations[i].Name < p.Migrations[j].Name })
	return p, nil
}

func isLaravel(root string) bool {
	if _, err := os.Stat(filepath.Join(root, "artisan")); err == nil {
		return true
	}
	b, err := os.ReadFile(filepath.Join(root, "composer.json"))
	if err != nil {
		return false
	}
	return strings.Contains(string(b), "laravel/framework")
}

func skipRel(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	rel = filepath.ToSlash(rel)
	switch filepath.Base(path) {
	case "vendor", "node_modules", "storage", "public", ".git":
		return true
	}
	return rel == "bootstrap/cache" || strings.HasPrefix(rel, "bootstrap/cache/")
}

func wantPHP(rel string) bool {
	switch {
	case strings.HasPrefix(rel, "routes/"):
		return true
	case strings.HasPrefix(rel, "database/migrations/"), strings.HasPrefix(rel, "database/seeders/"), strings.HasPrefix(rel, "database/factories/"):
		return true
	case strings.HasPrefix(rel, "config/"):
		return true
	case strings.HasPrefix(rel, "app/"):
		return !strings.HasPrefix(rel, "app/Providers/")
	case rel == "bootstrap/app.php":
		return true
	default:
		return false
	}
}

func absorb(p *inventory.Project, rel, text string) {
	switch {
	case isBlade(rel):
		p.Views = append(p.Views, ViewRef(rel))
		return
	case isPage(rel):
		p.Views = append(p.Views, ViewRef(rel))
		return
	case rel == ".env.example":
		p.EnvKeys = envKeys(text)
		return
	case !strings.HasSuffix(rel, ".php") || !wantPHP(rel):
		return
	}
	if strings.Contains(text, "<<<") {
		p.Warnings = append(p.Warnings, rel+": heredoc or nowdoc was left in place; check that file by hand")
	}
	classify(p, rel, text)
}

func classify(p *inventory.Project, rel, src string) {
	switch {
	case strings.HasPrefix(rel, "routes/"):
		p.Routes = append(p.Routes, Routes(src, rel, routeKind(rel))...)
		return
	case strings.HasPrefix(rel, "database/migrations/"):
		p.Migrations = append(p.Migrations, Migration(src, rel))
		return
	case strings.HasPrefix(rel, "database/seeders/"):
		if cl, ok := classOnly(src, rel, "seeder"); ok {
			p.Seeders = append(p.Seeders, cl)
		}
		return
	case strings.HasPrefix(rel, "database/factories/"):
		if cl, ok := classOnly(src, rel, "factory"); ok {
			p.Factories = append(p.Factories, cl)
		}
		return
	case strings.HasPrefix(rel, "config/"):
		p.Configs = append(p.Configs, configFile(src, rel))
		return
	case strings.Contains(rel, "/Enums/"):
		if cl, ok := enumOf(src, rel); ok {
			p.Enums = append(p.Enums, cl)
		}
		return
	case rel == "bootstrap/app.php" || strings.HasSuffix(rel, "Http/Kernel.php"):
		p.MiddlewareAlias = append(p.MiddlewareAlias, aliases(src, rel)...)
	}

	if m, ok := Model(src, rel); ok {
		p.Models = append(p.Models, m)
		return
	}
	if fr, ok := formRequestOf(src, rel); ok && (strings.Contains(rel, "/Requests/") || strings.Contains(src, "FormRequest")) {
		p.FormRequests = append(p.FormRequests, fr)
		return
	}
	if c, ok := controllerOf(src, rel); ok {
		p.Controllers = append(p.Controllers, c)
		return
	}
	if j, ok := jobOf(src, rel); ok {
		p.Jobs = append(p.Jobs, j)
		return
	}
	switch {
	case strings.Contains(rel, "/Mail/"):
		if cl, ok := classOnly(src, rel, "mail"); ok {
			p.Mailables = append(p.Mailables, cl)
		}
	case strings.Contains(rel, "/Events/"):
		if cl, ok := classOnly(src, rel, "event"); ok {
			p.Events = append(p.Events, cl)
		}
	case strings.Contains(rel, "/Listeners/"):
		if cl, ok := classOnly(src, rel, "listener"); ok {
			p.Listeners = append(p.Listeners, cl)
		}
	case strings.Contains(rel, "/Middleware/"):
		if cl, ok := classOnly(src, rel, "middleware"); ok {
			p.Middleware = append(p.Middleware, cl)
		}
	case strings.Contains(rel, "/Commands/"):
		if cl, ok := classOnly(src, rel, "command"); ok {
			p.Commands = append(p.Commands, cl)
		}
	case strings.Contains(rel, "/Policies/"):
		if cl, ok := classOnly(src, rel, "policy"); ok {
			p.Policies = append(p.Policies, cl)
		}
	case strings.Contains(rel, "/Notifications/"):
		if cl, ok := classOnly(src, rel, "notification"); ok {
			p.Notifications = append(p.Notifications, cl)
		}
	case strings.Contains(rel, "/Observers/"):
		if cl, ok := classOnly(src, rel, "observer"); ok {
			p.Observers = append(p.Observers, cl)
		}
	}
}

func routeKind(rel string) string {
	base := filepath.Base(rel)
	switch base {
	case "web.php":
		return "web"
	case "api.php":
		return "api"
	case "channels.php":
		return "channel"
	case "console.php":
		return "console"
	default:
		return "other"
	}
}

func readComposer(root string, p *inventory.Project) {
	b, err := os.ReadFile(filepath.Join(root, "composer.json"))
	if err != nil {
		return
	}
	var doc struct {
		Name    string            `json:"name"`
		Require map[string]string `json:"require"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		p.Warnings = append(p.Warnings, "composer.json: "+err.Error())
		return
	}
	p.Name = doc.Name
	p.PHP = doc.Require["php"]
	p.Laravel = doc.Require["laravel/framework"]
	for name := range doc.Require {
		if name == "php" {
			continue
		}
		p.Packages = append(p.Packages, name)
	}
	sort.Strings(p.Packages)
	for _, name := range p.Packages {
		if note, ok := packageNote(name); ok {
			p.Warnings = append(p.Warnings, note)
		}
	}
}

func packageNote(name string) (string, bool) {
	switch {
	case strings.Contains(name, "livewire"):
		return name + ": Livewire has no Laravel Go equivalent; rebuild the UI with Inertia or views", true
	case strings.Contains(name, "filament"):
		return name + ": Filament has no Laravel Go equivalent; rebuild the admin as handlers and Inertia pages", true
	case name == "laravel/sanctum" || name == "laravel/passport":
		return name + ": token auth is not a drop-in port; Laravel Go ships session auth and OAuth social login", true
	case name == "laravel/cashier":
		return name + ": billing stays an application service, wired in services/services.go", true
	case name == "laravel/horizon" || name == "laravel/telescope":
		return name + ": operations tooling is not part of the port; Laravel Go has queues and OpenTelemetry instead", true
	case strings.HasPrefix(name, "spatie/"):
		return name + ": third-party package; reimplement the behavior the app actually uses", true
	default:
		return "", false
	}
}
