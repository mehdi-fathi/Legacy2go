// Package plan classifies a scanned Laravel application into generate, review, and manual work.
package plan

import (
	"strings"

	"legacy2go/inventory"
	"legacy2go/mapping"
	"legacy2go/names"
)

const (
	Generate = "generate"
	Review   = "review"
	Manual   = "manual"
)

// Item is one porting task. Queue order is Phase, then ID.
// SourceText is a bounded copy of the PHP or template an agent should port.
type Item struct {
	ID         string   `json:"id"`
	Phase      int      `json:"phase"`
	Area       string   `json:"area"`
	Name       string   `json:"name"`
	Source     string   `json:"source"`
	Target     string   `json:"target"`
	Status     string   `json:"status"`
	Summary    string   `json:"summary"`
	Notes      []string `json:"notes,omitempty"`
	DependsOn  []string `json:"depends_on,omitempty"`
	SourceText string   `json:"source_text,omitempty"`
}

// Plan is the full porting list for one application.
type Plan struct {
	Project *inventory.Project `json:"-"`
	Module  string             `json:"module"`
	Items   []Item             `json:"items"`
}

// Build classifies p. module is the Laravel Go module path, usually "app".
func Build(p *inventory.Project, module string) *Plan {
	if module == "" {
		module = "app"
	}
	pl := &Plan{Project: p, Module: module}
	pl.Items = append(pl.Items, Item{
		Area:    "application",
		Name:    p.Name,
		Source:  p.Root,
		Target:  "laravel new",
		Status:  Manual,
		Summary: "Create a Laravel Go application, then copy generated/ into it. This package does not run laravel new.",
	})
	for _, warn := range p.Warnings {
		pl.Items = append(pl.Items, Item{
			Area: "packages", Name: warn, Status: Manual, Summary: warn,
		})
	}
	for _, route := range p.Routes {
		pl.Items = append(pl.Items, routeItem(route))
	}
	for _, model := range p.Models {
		pl.Items = append(pl.Items, modelItem(p, model))
	}
	for _, mig := range p.Migrations {
		pl.Items = append(pl.Items, migrationItem(mig))
	}
	for _, c := range p.Controllers {
		for _, method := range c.Methods {
			pl.Items = append(pl.Items, handlerItem(c, method))
		}
	}
	for _, fr := range p.FormRequests {
		pl.Items = append(pl.Items, requestItem(p, fr))
	}
	for _, job := range p.Jobs {
		notes := append([]string{}, job.Notes...)
		for _, field := range mapping.JobFields(job.Properties, func(name string) bool {
			return p.ModelByName(name) != nil
		}) {
			if field.Note != "" {
				notes = append(notes, field.Note)
			}
		}
		pl.Items = append(pl.Items, Item{
			Area: "jobs", Name: job.Name, Source: job.File,
			Target:  "jobs/" + names.Snake(job.Name) + ".go",
			Status:  Review,
			Summary: "Skeleton job. The Handle method is empty; port the PHP handle body.",
			Notes:   notes,
		})
	}
	for _, m := range p.Mailables {
		pl.Items = append(pl.Items, classItem("mail", m, "mails/"+names.Snake(m.Name)+".go",
			"Mailable struct whose Build method returns a mail.Message. Confirm the mail guide before writing it."))
	}
	for _, ev := range p.Events {
		pl.Items = append(pl.Items, classItem("events", ev, "events/"+names.Snake(ev.Name)+".go",
			"Event struct. Add BroadcastOn only if the PHP event was broadcast."))
	}
	for _, ln := range p.Listeners {
		note := "Listener function registered in listeners.All."
		if ln.Detail != "" {
			note += " It handles " + ln.Detail + "."
		}
		pl.Items = append(pl.Items, classItem("listeners", ln, "listeners/"+names.Snake(ln.Name)+".go", note))
	}
	for _, mw := range p.Middleware {
		pl.Items = append(pl.Items, classItem("middleware", mw, "a feature package, not a package named middleware",
			mw.Name+" becomes a function in the feature it protects. A package named middleware would clash with go.laravel.com/middleware."))
	}
	for _, cmd := range p.Commands {
		summary := "Console command registered in commands.All."
		if cmd.Detail != "" {
			summary += " PHP signature: " + cmd.Detail
		}
		pl.Items = append(pl.Items, classItem("commands", cmd, "commands/"+names.Snake(cmd.Name)+".go", summary))
	}
	for _, policy := range p.Policies {
		pl.Items = append(pl.Items, classItem("policies", policy, "models/ or policies/",
			policy.Name+" becomes auth.Ability checks. Keep them beside the model unless the app already uses policies/."))
	}
	for _, seeder := range p.Seeders {
		item := classItem("seeders", seeder, "database/seeders/"+names.Snake(seeder.Name)+".go",
			"Seeder function registered in seeders.All.")
		item.Status = Review
		pl.Items = append(pl.Items, item)
	}
	for _, factory := range p.Factories {
		item := classItem("factories", factory, "database/factories/"+names.Snake(factory.Name)+".go",
			"Model factory. Check the factories guide before writing it.")
		item.Status = Review
		pl.Items = append(pl.Items, item)
	}
	for _, note := range p.Notifications {
		item := classItem("notifications", note, "notifications/"+names.Snake(note.Name)+".go",
			"Notification type. Confirm the notifications guide before writing it.")
		item.Status = Review
		pl.Items = append(pl.Items, item)
	}
	for _, obs := range p.Observers {
		pl.Items = append(pl.Items, classItem("observers", obs, "model hooks or events",
			obs.Name+" becomes model hooks or events. Laravel Go does not use an observer registry."))
	}
	for _, enum := range p.Enums {
		item := classItem("enums", enum, "beside the model that uses it",
			"Go type for "+enum.Name+".")
		if enum.Detail != "" {
			item.Summary += " Cases: " + enum.Detail + "."
		}
		item.Status = Review
		pl.Items = append(pl.Items, item)
	}
	for _, view := range p.Views {
		target := "resources/js/pages/" + view.Name
		summary := "Inertia page " + view.Name + "."
		if view.Kind == "blade" {
			target = "resources/js/pages or resources/views"
			summary = "Blade view " + view.Name + ". Rebuild it as an Inertia page or a Laravel Go view."
		}
		pl.Items = append(pl.Items, Item{
			Area: "views", Name: view.Name, Source: view.File, Target: target, Status: Manual, Summary: summary,
		})
	}
	if len(p.Configs) > 0 || len(p.EnvKeys) > 0 {
		var notes []string
		for _, cfg := range p.Configs {
			if len(cfg.Keys) == 0 {
				notes = append(notes, cfg.File)
				continue
			}
			notes = append(notes, cfg.File+": "+strings.Join(cfg.Keys, ", "))
		}
		if len(p.EnvKeys) > 0 {
			notes = append(notes, ".env.example keys: "+strings.Join(p.EnvKeys, ", "))
		}
		pl.Items = append(pl.Items, Item{
			Area:    "config",
			Name:    "environment",
			Source:  ".env.example",
			Target:  ".env and bootstrap/app.go",
			Status:  Manual,
			Summary: "Map config keys to environment variables. Values from .env.example are not copied.",
			Notes:   notes,
		})
	}
	finalize(pl)
	return pl
}

func routeItem(route inventory.Route) Item {
	item := Item{
		Area:   "routes",
		Name:   route.Method + " " + route.URI,
		Source: route.File,
		Status: Generate,
	}
	switch {
	case route.Kind == "channel":
		item.Target = "routes/channels.go"
		item.Status = Manual
		item.Summary = "Broadcast channel " + route.URI + ". Authorize it in Channels with the same rules as the PHP callback."
	case route.Kind == "console" || route.Action == "view" || route.Action == "redirect" || route.Handler == "closure" || route.Action == "closure":
		item.Target = "routes/" + routeFile(route.Kind)
		item.Status = Manual
		item.Summary = "Closure, view, or redirect. Write a handler or an Inertia page; do not paste the PHP closure into Go."
	default:
		pkg := names.HandlerPackage(route.Controller, route.Handler)
		fn := names.HandlerFunc(route.Method, route.Handler)
		item.Target = "routes/" + routeFile(route.Kind) + " → " + pkg + "." + fn
		item.Summary = route.Action
		if route.Name != "" {
			item.Summary += " named " + route.Name
		}
		if len(route.Middleware) > 0 {
			item.Status = Review
			item.Notes = append(item.Notes, "PHP middleware not copied onto the Go route: "+strings.Join(route.Middleware, ", "))
		}
		if !names.IsCRUD(route.Handler) && route.Handler != "__invoke" {
			item.Status = Review
			item.Notes = append(item.Notes, "custom action; the handler package name is a hint and can be renamed to a domain noun")
		}
	}
	return item
}

func routeFile(kind string) string {
	switch kind {
	case "api":
		return "api.go"
	case "channel":
		return "channels.go"
	default:
		return "web.go"
	}
}

func modelItem(p *inventory.Project, model inventory.Model) Item {
	item := Item{
		Area:    "models",
		Name:    model.Name,
		Source:  model.File,
		Target:  "models/" + names.Snake(model.Name) + ".go",
		Status:  Generate,
		Summary: "Table " + model.Table,
		Notes:   append([]string{}, model.Notes...),
	}
	for _, rel := range model.Relations {
		if _, note, ok := mapping.RelationLine(rel, func(name string) bool {
			return p.ModelByName(name) != nil
		}); !ok {
			item.Notes = append(item.Notes, note)
		}
	}
	if len(item.Notes) > 0 {
		item.Status = Review
	}
	return item
}

func migrationItem(mig inventory.Migration) Item {
	item := Item{
		Area:    "migrations",
		Name:    mig.Name,
		Source:  mig.File,
		Target:  "database/migrations/" + mig.Name + ".go",
		Status:  Generate,
		Summary: "Schema builder migration",
		Notes:   append([]string{}, mig.Notes...),
	}
	if len(mig.Changes) == 0 {
		item.Status = Manual
		item.Summary = "No Schema::create or Schema::table call was parsed."
		return item
	}
	for _, change := range mig.Changes {
		for _, col := range change.Columns {
			_, notes := mapping.ColumnExpr(col)
			item.Notes = append(item.Notes, notes...)
		}
	}
	if len(item.Notes) > 0 {
		item.Status = Review
	}
	return item
}

func handlerItem(c inventory.Controller, method inventory.Method) Item {
	pkg := names.HandlerPackage(c.Name, method.Name)
	item := Item{
		Area:    "handlers",
		Name:    c.Name + "@" + method.Name,
		Source:  c.File,
		Target:  "handlers/" + pkg + "/" + pkg + ".go",
		Status:  Review,
		Summary: "Skeleton handler. Replace the stub with the PHP method's behavior.",
		Notes:   append(append([]string{}, method.Notes...), c.Notes...),
	}
	if !names.IsCRUD(method.Name) {
		item.Notes = append(item.Notes, "not a resource verb; prefer a focused handler package whose actions are Store, Show, Update, or Destroy")
	}
	return item
}

func requestItem(p *inventory.Project, fr inventory.FormRequest) Item {
	item := Item{
		Area:    "validation",
		Name:    fr.Name,
		Source:  fr.File,
		Target:  "handler package beside the action that type-hints it",
		Status:  Generate,
		Summary: "Typed request struct and Rules method",
		Notes:   append([]string{}, fr.Notes...),
	}
	for _, field := range mapping.Fields(fr, p.Models) {
		item.Notes = append(item.Notes, field.Notes...)
	}
	if len(item.Notes) > 0 {
		item.Status = Review
	}
	return item
}

func classItem(area string, cl inventory.Class, target, summary string) Item {
	return Item{
		Area: area, Name: cl.Name, Source: cl.File, Target: target,
		Status: Manual, Summary: summary, Notes: append([]string{}, cl.Notes...),
	}
}
