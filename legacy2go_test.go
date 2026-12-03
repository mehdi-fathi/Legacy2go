package legacy2go

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"legacy2go/plan"
)

func TestBlogPort(t *testing.T) {
	project, err := Scan(fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if project.Name != "acme/blog" {
		t.Fatalf("name = %s", project.Name)
	}
	if project.Laravel != "^11.0" {
		t.Fatalf("laravel = %s", project.Laravel)
	}
	if len(project.Routes) != 7 {
		t.Fatalf("routes = %d %#v", len(project.Routes), project.Routes)
	}
	if len(project.Models) != 2 || len(project.Migrations) != 2 || len(project.Controllers) != 1 {
		t.Fatalf("models %d migrations %d controllers %d", len(project.Models), len(project.Migrations), len(project.Controllers))
	}
	if len(project.FormRequests) != 1 || len(project.Jobs) != 1 || len(project.Mailables) != 1 {
		t.Fatalf("requests %d jobs %d mail %d", len(project.FormRequests), len(project.Jobs), len(project.Mailables))
	}
	if len(project.Events) != 1 || len(project.Listeners) != 1 || len(project.Middleware) != 1 {
		t.Fatalf("events %d listeners %d middleware %d", len(project.Events), len(project.Listeners), len(project.Middleware))
	}
	if len(project.Commands) != 1 || len(project.Policies) != 1 || len(project.MiddlewareAlias) != 1 {
		t.Fatalf("commands %d policies %d aliases %d", len(project.Commands), len(project.Policies), len(project.MiddlewareAlias))
	}
	if project.Listeners[0].Detail != "PostPublished" {
		t.Fatalf("listener = %#v", project.Listeners[0])
	}
	if project.Commands[0].Detail != "posts:prune {--days=30}" {
		t.Fatalf("command = %#v", project.Commands[0])
	}

	post := project.ModelByName("Post")
	if post == nil || post.Table != "posts" || !post.SoftDeletes || len(post.Relations) != 2 {
		t.Fatalf("post = %#v", post)
	}
	if len(project.Views) != 3 || len(project.Seeders) != 1 || len(project.Factories) != 1 {
		t.Fatalf("views %d seeders %d factories %d", len(project.Views), len(project.Seeders), len(project.Factories))
	}
	if len(project.Notifications) != 1 || len(project.Observers) != 1 || len(project.Enums) != 1 {
		t.Fatalf("notifications %d observers %d enums %d", len(project.Notifications), len(project.Observers), len(project.Enums))
	}
	if project.Enums[0].Detail != "Draft, Published" {
		t.Fatalf("enum = %#v", project.Enums[0])
	}
	if len(project.EnvKeys) != 3 || len(project.Configs) != 1 || len(project.Configs[0].Keys) != 2 {
		t.Fatalf("env %#v config %#v", project.EnvKeys, project.Configs)
	}
	var sawView bool
	for _, method := range project.Controllers[0].Methods {
		for _, note := range method.Notes {
			if strings.Contains(note, "posts.index") {
				sawView = true
			}
		}
	}
	if !sawView {
		t.Fatalf("controller methods = %#v", project.Controllers[0].Methods)
	}

	dir := t.TempDir()
	built := Build(project, "app")
	var migPhase, handlerPhase int
	var store plan.Item
	for _, item := range built.Queue() {
		if item.Area == "migrations" && migPhase == 0 {
			migPhase = item.Phase
		}
		if item.Name == "PostController@store" {
			handlerPhase = item.Phase
			store = item
		}
	}
	if migPhase == 0 || handlerPhase <= migPhase {
		t.Fatalf("phases migration %d handler %d", migPhase, handlerPhase)
	}
	if !strings.Contains(store.SourceText, "function store") {
		t.Fatalf("store source = %s", store.SourceText)
	}
	if !dependsOn(store, "models:") || !dependsOn(store, "validation:") {
		t.Fatalf("depends = %#v", store.DependsOn)
	}
	if err := Write(dir, built); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(readOut(t, dir, "queue.json"), "PostController@store") {
		t.Fatal("queue.json missing store task")
	}

	model := readOut(t, dir, "generated/models/post.go")
	if !strings.Contains(model, `model:"belongs_to"`) || strings.Contains(model, "[]Comment") {
		t.Fatalf("model = %s", model)
	}
	if !strings.Contains(model, "DeletedAt") || !strings.Contains(model, `db:",default"`) {
		t.Fatalf("model fields = %s", model)
	}

	migration := readOut(t, dir, "generated/database/migrations/2024_01_01_000000_create_posts_table.go")
	if !strings.Contains(migration, `table.ForeignID("user_id").Constrained().CascadeOnDelete()`) {
		t.Fatalf("migration = %s", migration)
	}
	if !strings.Contains(migration, `table.Index("user_id", "published_at")`) || !strings.Contains(migration, "table.Timestamps()") {
		t.Fatalf("migration extras = %s", migration)
	}
	alter := readOut(t, dir, "generated/database/migrations/2024_01_02_000000_add_excerpt_to_posts_table.go")
	if !strings.Contains(alter, `schema.Alter(ctx, "posts"`) || !strings.Contains(alter, `table.String("excerpt").Nullable()`) {
		t.Fatalf("alter = %s", alter)
	}

	web := readOut(t, dir, "generated/routes/web.go")
	if !strings.Contains(web, `route.Get("/posts", posts.Index).Name("posts.index")`) {
		t.Fatalf("web = %s", web)
	}
	if !strings.Contains(web, `postspublish.Store`) || strings.Contains(web, `route.Get("/",`) {
		t.Fatalf("web routes = %s", web)
	}
	api := readOut(t, dir, "generated/routes/api.go")
	if !strings.Contains(api, "func API(") || !strings.Contains(api, `route.Get("/posts", posts.Index)`) {
		t.Fatalf("api = %s", api)
	}

	handler := readOut(t, dir, "generated/handlers/posts/posts.go")
	if !strings.Contains(handler, "type StorePost struct") || !strings.Contains(handler, "rule.Max(255)") {
		t.Fatalf("handler = %s", handler)
	}
	if !strings.Contains(handler, "model.Unique[models.Post]()") || !strings.Contains(handler, "Excerpt *string") {
		t.Fatalf("rules = %s", handler)
	}
	publish := readOut(t, dir, "generated/handlers/postspublish/postspublish.go")
	if !strings.Contains(publish, "func Store(") {
		t.Fatalf("publish = %s", publish)
	}

	job := readOut(t, dir, "generated/jobs/publish_post.go")
	if !strings.Contains(job, "queue:\"model\"") || !strings.Contains(job, "Reason string") {
		t.Fatalf("job = %s", job)
	}
	if !strings.Contains(readOut(t, dir, "generated/jobs/jobs.go"), "PublishPost{}") {
		t.Fatal("jobs.All")
	}

	md := readOut(t, dir, "MIGRATION.md")
	if !strings.Contains(md, "manual") || !strings.Contains(md, "sanctum") || !strings.Contains(md, "closure") {
		t.Fatalf("plan = %s", md)
	}
}

func TestRejectsNonLaravel(t *testing.T) {
	dir := t.TempDir()
	if _, err := Scan(dir); err == nil {
		t.Fatal("expected error")
	}
}

func dependsOn(item plan.Item, prefix string) bool {
	for _, id := range item.DependsOn {
		if strings.HasPrefix(id, prefix) {
			return true
		}
	}
	return false
}

func fixture(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Join(filepath.Dir(file), "testdata", "blog")
}

func readOut(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
