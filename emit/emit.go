// Package emit writes the Laravel Go files a scan can produce mechanically.
package emit

import (
	"fmt"
	"go/format"
	"sort"
	"strings"

	"legacy2go/extract"
	"legacy2go/inventory"
	"legacy2go/mapping"
	"legacy2go/names"
	"legacy2go/plan"
)

// File is one generated Go source file, relative to the output directory.
type File struct {
	Path string
	Body []byte
}

// Files builds Go skeletons for plan. Handlers and jobs compile, and their bodies are stubs.
func Files(pl *plan.Plan) ([]File, error) {
	if pl == nil || pl.Project == nil {
		return nil, fmt.Errorf("missing plan")
	}
	p := pl.Project
	module := pl.Module
	var files []File
	var migrations []inventory.Migration

	for _, model := range p.Models {
		body, err := modelFile(p, model)
		if err != nil {
			return nil, err
		}
		files = append(files, File{Path: "generated/models/" + names.Snake(model.Name) + ".go", Body: body})
	}
	for _, mig := range p.Migrations {
		if len(mig.Changes) == 0 {
			continue
		}
		body, err := migrationFile(mig)
		if err != nil {
			return nil, err
		}
		files = append(files, File{Path: "generated/database/migrations/" + mig.Name + ".go", Body: body})
		migrations = append(migrations, mig)
	}
	if len(migrations) > 0 {
		body, err := migrationList(migrations)
		if err != nil {
			return nil, err
		}
		files = append(files, File{Path: "generated/database/migrations/migrations.go", Body: body})
	}

	handlers, err := handlerFiles(p, module)
	if err != nil {
		return nil, err
	}
	files = append(files, handlers...)
	routes, err := routeFiles(p, module)
	if err != nil {
		return nil, err
	}
	files = append(files, routes...)

	var jobs []inventory.Job
	for _, job := range p.Jobs {
		body, err := jobFile(p, job, module)
		if err != nil {
			return nil, err
		}
		files = append(files, File{Path: "generated/jobs/" + names.Snake(job.Name) + ".go", Body: body})
		jobs = append(jobs, job)
	}
	if len(jobs) > 0 {
		body, err := jobList(jobs)
		if err != nil {
			return nil, err
		}
		files = append(files, File{Path: "generated/jobs/jobs.go", Body: body})
	}
	return files, nil
}

func gofmt(path, src string) ([]byte, error) {
	out, err := format.Source([]byte(src))
	if err != nil {
		return nil, fmt.Errorf("%s: %w\n%s", path, err, src)
	}
	return out, nil
}

func modelFile(p *inventory.Project, model inventory.Model) ([]byte, error) {
	cols := columnsFor(p, model.Table)
	flags := tableFlags(p, model.Table)
	imports := map[string]bool{}
	var fields []string
	seen := map[string]bool{"id": true}

	fields = append(fields, "\tID int64 `json:\"id\"`")
	for _, col := range cols {
		if col.Name == "" || col.Name == "id" || col.Name == "created_at" || col.Name == "updated_at" || col.Name == "deleted_at" {
			continue
		}
		typ, imp := mapping.GoType(col)
		if imp != "" {
			imports[imp] = true
		}
		fields = append(fields, "\t"+names.Camel(col.Name)+" "+typ+" "+fieldTag(col.Name, contains(model.Hidden, col.Name), col.Default != "" && literalDefault(col.Default)))
		seen[col.Name] = true
	}
	casts := map[string]inventory.Cast{}
	for _, cast := range model.Casts {
		casts[cast.Column] = cast
	}
	for _, name := range model.Fillable {
		if seen[name] {
			continue
		}
		typ := "string"
		if cast, ok := casts[name]; ok {
			var imp string
			var nullable bool
			typ, imp, nullable = mapping.CastType(cast.Type)
			if nullable && !strings.HasPrefix(typ, "*") && !strings.HasPrefix(typ, "[]") {
				typ = "*" + typ
			}
			if imp != "" {
				imports[imp] = true
			}
		}
		fields = append(fields, "\t"+names.Camel(name)+" "+typ+" "+fieldTag(name, contains(model.Hidden, name), false))
		seen[name] = true
	}
	for _, name := range model.Hidden {
		if seen[name] {
			continue
		}
		fields = append(fields, "\t"+names.Camel(name)+" string "+fieldTag(name, true, false))
		seen[name] = true
	}
	if model.Timestamps || flags.timestamps {
		imports["time"] = true
		fields = append(fields,
			"\tCreatedAt time.Time `json:\"created_at\"`",
			"\tUpdatedAt time.Time `json:\"updated_at\"`",
		)
	}
	if model.SoftDeletes || flags.soft {
		imports["time"] = true
		fields = append(fields, "\tDeletedAt *time.Time `json:\"deleted_at\"`")
	}
	for _, rel := range model.Relations {
		line, _, ok := mapping.RelationLine(rel, func(name string) bool {
			return p.ModelByName(name) != nil
		})
		if ok {
			fields = append(fields, "\t"+line)
		}
	}

	var b strings.Builder
	b.WriteString("package models\n\n")
	writeImports(&b, imports, nil)
	b.WriteString("type " + model.Name + " struct {\n")
	b.WriteString(strings.Join(fields, "\n"))
	b.WriteString("\n}\n")
	return gofmt("models/"+model.Name+".go", b.String())
}

func fieldTag(jsonName string, hidden, withDefault bool) string {
	if hidden {
		jsonName = "-"
	}
	if withDefault {
		return fmt.Sprintf("`json:%q db:%q`", jsonName, ",default")
	}
	return fmt.Sprintf("`json:%q`", jsonName)
}

func literalDefault(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return false
	}
	if raw == "true" || raw == "false" {
		return true
	}
	if len(raw) >= 2 && (raw[0] == '\'' || raw[0] == '"') {
		return true
	}
	for _, r := range raw {
		if r < '0' || r > '9' {
			if r == '.' || r == '-' {
				continue
			}
			return false
		}
	}
	return true
}

type flags struct {
	timestamps bool
	soft       bool
}

func tableFlags(p *inventory.Project, table string) flags {
	var f flags
	for _, mig := range p.Migrations {
		for _, change := range mig.Changes {
			if change.Table != table {
				continue
			}
			f.timestamps = f.timestamps || change.Timestamps
			f.soft = f.soft || change.SoftDeletes
		}
	}
	return f
}

func columnsFor(p *inventory.Project, table string) []inventory.Column {
	var cols []inventory.Column
	seen := map[string]bool{}
	for _, mig := range p.Migrations {
		for _, change := range mig.Changes {
			if change.Table != table {
				continue
			}
			for _, col := range change.Columns {
				if col.Name == "" || seen[col.Name] {
					continue
				}
				seen[col.Name] = true
				cols = append(cols, col)
			}
		}
	}
	return cols
}

func migrationFile(mig inventory.Migration) ([]byte, error) {
	var b strings.Builder
	b.WriteString("package migrations\n\nimport (\n\t\"context\"\n\n\t\"go.laravel.com/schema\"\n)\n\n")
	b.WriteString("func " + extract.FuncName(mig.File) + "(ctx context.Context) error {\n")
	if len(mig.Changes) == 1 {
		b.WriteString("\treturn " + changeCall(mig.Changes[0]) + "\n}\n")
	} else {
		for i, change := range mig.Changes {
			if i == len(mig.Changes)-1 {
				b.WriteString("\treturn " + changeCall(change) + "\n")
				continue
			}
			b.WriteString("\tif err := " + changeCall(change) + "; err != nil {\n\t\treturn err\n\t}\n")
		}
		b.WriteString("}\n")
	}
	return gofmt("database/migrations/"+mig.Name+".go", b.String())
}

func changeCall(change inventory.TableChange) string {
	fn := "schema.Create"
	if change.Action == "alter" {
		fn = "schema.Alter"
	}
	var body strings.Builder
	body.WriteString(fn + "(ctx, " + fmt.Sprintf("%q", change.Table) + ", func(table *schema.Blueprint) {\n")
	for _, col := range change.Columns {
		expr, notes := mapping.ColumnExpr(col)
		if expr == "" {
			for _, note := range notes {
				body.WriteString("\t\t// " + note + "\n")
			}
			continue
		}
		body.WriteString("\t\ttable." + expr + "\n")
	}
	for _, idx := range change.Indexes {
		method := "Index"
		if idx.Kind == "unique" {
			method = "Unique"
		}
		quoted := make([]string, len(idx.Columns))
		for i, col := range idx.Columns {
			quoted[i] = fmt.Sprintf("%q", col)
		}
		body.WriteString("\t\ttable." + method + "(" + strings.Join(quoted, ", ") + ")\n")
	}
	for _, fk := range change.Foreigns {
		if fk.Column == "" || fk.Table == "" {
			continue
		}
		call := "table.Foreign(" + fmt.Sprintf("%q", fk.Column) + ").References(" + fmt.Sprintf("%q", fk.Table)
		if fk.On != "" && fk.On != "id" {
			call += ", " + fmt.Sprintf("%q", fk.On)
		}
		call += ")"
		switch fk.OnDelete {
		case "cascade":
			call += ".CascadeOnDelete()"
		case "null":
			call += ".NullOnDelete()"
		}
		if fk.OnUpdate == "cascade" {
			call += ".CascadeOnUpdate()"
		}
		body.WriteString("\t\t" + call + "\n")
	}
	for _, name := range change.Drops {
		if name == "dropForeign" || name == "dropIndex" || name == "dropUnique" || name == "dropPrimary" {
			continue
		}
		body.WriteString("\t\ttable.DropColumn(" + fmt.Sprintf("%q", name) + ")\n")
	}
	for _, ren := range change.Renames {
		body.WriteString("\t\ttable.RenameColumn(" + fmt.Sprintf("%q, %q", ren.From, ren.To) + ")\n")
	}
	if change.Timestamps {
		body.WriteString("\t\ttable.Timestamps()\n")
	}
	if change.SoftDeletes {
		body.WriteString("\t\ttable.SoftDeletes()\n")
	}
	body.WriteString("\t})")
	return body.String()
}

func migrationList(migs []inventory.Migration) ([]byte, error) {
	sort.Slice(migs, func(i, j int) bool { return migs[i].Name < migs[j].Name })
	var b strings.Builder
	b.WriteString("package migrations\n\nimport \"go.laravel.com/db\"\n\nvar All = []db.Migration{\n")
	for _, mig := range migs {
		fmt.Fprintf(&b, "\t{Name: %q, Run: %s},\n", mig.Name, extract.FuncName(mig.File))
	}
	b.WriteString("}\n")
	return gofmt("database/migrations/migrations.go", b.String())
}

type handler struct {
	pkg      string
	model    string
	param    string
	funcs    []hfunc
	requests []*inventory.FormRequest
}

type hfunc struct {
	name    string
	kind    string
	request string
}

func handlerFiles(p *inventory.Project, module string) ([]File, error) {
	units := map[string]*handler{}
	order := []string{}
	ensure := func(pkg, model, param string) *handler {
		h, ok := units[pkg]
		if !ok {
			h = &handler{pkg: pkg, model: model, param: param}
			units[pkg] = h
			order = append(order, pkg)
		}
		if h.model == "" {
			h.model = model
		}
		if h.param == "" {
			h.param = param
		}
		return h
	}
	for _, route := range p.Routes {
		if route.Handler == "" || route.Handler == "closure" || route.Kind == "channel" || route.Kind == "console" || route.Action == "view" || route.Action == "redirect" {
			continue
		}
		pkg := names.HandlerPackage(route.Controller, route.Handler)
		fn := names.HandlerFunc(route.Method, route.Handler)
		model := modelFor(p, route.Controller)
		param := routeParam(route.URI)
		h := ensure(pkg, model, param)
		if !hasFunc(h, fn) {
			hf := hfunc{name: fn, kind: strings.ToLower(route.Handler)}
			if ctrl := controllerBy(p, route.Controller); ctrl != nil {
				if method := methodBy(ctrl, route.Handler); method != nil {
					if fr := requestFor(p, method); fr != nil {
						hf.request = structName(fr.Name)
						h.requests = appendRequest(h.requests, fr)
					}
				}
			}
			h.funcs = append(h.funcs, hf)
		}
	}
	var files []File
	for _, pkg := range order {
		body, err := writeHandler(units[pkg], p, module)
		if err != nil {
			return nil, err
		}
		files = append(files, File{Path: "generated/handlers/" + pkg + "/" + pkg + ".go", Body: body})
	}
	return files, nil
}

func writeHandler(h *handler, p *inventory.Project, module string) ([]byte, error) {
	imports := map[string]bool{"go.laravel.com/web": true}
	app := []string{}
	needsHTTP := false
	needsModel := false
	needsRule := false
	needsValidation := false
	needsTime := false
	var structs []string
	seenReq := map[string]bool{}
	for _, fr := range h.requests {
		if fr == nil || seenReq[fr.Name] {
			continue
		}
		seenReq[fr.Name] = true
		fields := mapping.Fields(*fr, p.Models)
		needsValidation = true
		var lines []string
		var rules []string
		for _, field := range fields {
			lines = append(lines, fmt.Sprintf("\t%s %s `json:%q`", field.Name, field.Type, field.JSON))
			if strings.Contains(field.Type, "time.Time") {
				needsTime = true
			}
			if strings.Contains(field.Type, "validation.") {
				needsValidation = true
			}
			if len(field.Rules) == 0 {
				continue
			}
			rules = append(rules, "\t\trule.Field(&f."+field.Name+", "+strings.Join(field.Rules, ", ")+"),")
			for _, rule := range field.Rules {
				if strings.HasPrefix(rule, "rule.") {
					needsRule = true
				}
				if strings.Contains(rule, "model.") {
					needsModel = true
				}
			}
		}
		name := structName(fr.Name)
		structs = append(structs, "type "+name+" struct {\n"+strings.Join(lines, "\n")+"\n}\n\nfunc (f *"+name+") Rules() validation.Rules {\n\treturn validation.For(f,\n"+strings.Join(rules, "\n")+"\n\t)\n}\n")
	}
	var fns []string
	for _, fn := range h.funcs {
		switch fn.name {
		case "Index":
			if h.model == "" {
				needsHTTP = true
				fns = append(fns, "func Index(r *web.Request) *web.Response {\n\treturn web.Abort(http.StatusNotImplemented)\n}")
				continue
			}
			needsModel = true
			fns = append(fns, "func Index(r *web.Request) *web.Response {\n\trows, err := model.Query[models."+h.model+"]().Latest(\"id\").Get(r)\n\tif err != nil {\n\t\treturn web.Fail(err)\n\t}\n\treturn web.JSON(rows)\n}")
		case "Show":
			if h.model == "" || h.param == "" {
				needsHTTP = true
				fns = append(fns, "func Show(r *web.Request) *web.Response {\n\treturn web.Abort(http.StatusNotImplemented)\n}")
				continue
			}
			needsModel = true
			fns = append(fns, "func Show(r *web.Request) *web.Response {\n\trow, err := model.FromRoute[models."+h.model+"](r, \""+h.param+"\")\n\tif err != nil {\n\t\treturn web.Fail(err)\n\t}\n\treturn web.JSON(row)\n}")
		case "Store", "Update":
			if fn.request == "" {
				needsHTTP = true
				fns = append(fns, "func "+fn.name+"(r *web.Request) *web.Response {\n\treturn web.Abort(http.StatusNotImplemented)\n}")
				continue
			}
			fns = append(fns, "func "+fn.name+"(r *web.Request) *web.Response {\n\tin, err := r.Validate["+fn.request+"]()\n\tif err != nil {\n\t\treturn web.Fail(err)\n\t}\n\treturn web.JSON(in)\n}")
		default:
			needsHTTP = true
			fns = append(fns, "func "+fn.name+"(r *web.Request) *web.Response {\n\treturn web.Abort(http.StatusNotImplemented)\n}")
		}
	}
	if needsHTTP {
		imports["net/http"] = true
	}
	if needsTime {
		imports["time"] = true
	}
	if needsModel {
		imports["go.laravel.com/model"] = true
		app = append(app, module+"/models")
	}
	if needsValidation {
		imports["go.laravel.com/validation"] = true
	}
	if needsRule {
		imports["go.laravel.com/validation/rule"] = true
	}
	var b strings.Builder
	b.WriteString("package " + h.pkg + "\n\n")
	writeImports(&b, imports, app)
	b.WriteString(strings.Join(structs, "\n"))
	if len(structs) > 0 {
		b.WriteString("\n")
	}
	b.WriteString(strings.Join(fns, "\n\n"))
	b.WriteString("\n")
	return gofmt("handlers/"+h.pkg+".go", b.String())
}

func routeFiles(p *inventory.Project, module string) ([]File, error) {
	var files []File
	for _, kind := range []string{"web", "api"} {
		var lines []string
		pkgs := map[string]bool{}
		for _, route := range p.Routes {
			if route.Kind != kind || route.Handler == "" || route.Handler == "closure" || route.Action == "view" || route.Action == "redirect" {
				continue
			}
			pkg := names.HandlerPackage(route.Controller, route.Handler)
			fn := names.HandlerFunc(route.Method, route.Handler)
			method := httpMethod(route.Method)
			if method == "" {
				continue
			}
			call := fmt.Sprintf("\troute.%s(%q, %s.%s)", method, route.URI, pkg, fn)
			if route.Name != "" {
				call += fmt.Sprintf(".Name(%q)", route.Name)
			}
			lines = append(lines, call)
			pkgs[pkg] = true
		}
		if len(lines) == 0 {
			continue
		}
		fn := "Web"
		if kind == "api" {
			fn = "API"
		}
		var b strings.Builder
		b.WriteString("package routes\n\n")
		app := make([]string, 0, len(pkgs))
		for pkg := range pkgs {
			app = append(app, module+"/handlers/"+pkg)
		}
		sort.Strings(app)
		writeImports(&b, map[string]bool{
			"go.laravel.com/config":  true,
			"go.laravel.com/routing": true,
		}, app)
		b.WriteString("func " + fn + "(route *routing.Router, cfg *config.Config) {\n")
		b.WriteString(strings.Join(lines, "\n"))
		b.WriteString("\n}\n")
		body, err := gofmt("routes/"+kind+".go", b.String())
		if err != nil {
			return nil, err
		}
		name := "web.go"
		if kind == "api" {
			name = "api.go"
		}
		files = append(files, File{Path: "generated/routes/" + name, Body: body})
	}
	return files, nil
}

func httpMethod(method string) string {
	switch strings.ToUpper(method) {
	case "GET":
		return "Get"
	case "POST":
		return "Post"
	case "PUT":
		return "Put"
	case "PATCH":
		return "Patch"
	case "DELETE":
		return "Delete"
	case "OPTIONS":
		return "Options"
	default:
		return ""
	}
}

func jobFile(p *inventory.Project, job inventory.Job, module string) ([]byte, error) {
	fields := mapping.JobFields(job.Properties, func(name string) bool {
		return p.ModelByName(name) != nil
	})
	imports := map[string]bool{"context": true}
	app := []string{}
	var lines []string
	for _, field := range fields {
		if field.Line == "" {
			continue
		}
		lines = append(lines, "\t"+field.Line)
		if field.Import != "" {
			imports[field.Import] = true
		}
		if field.Model {
			app = append(app, module+"/models")
		}
	}
	var b strings.Builder
	b.WriteString("package jobs\n\n")
	writeImports(&b, imports, unique(app))
	b.WriteString("type " + job.Name + " struct {\n")
	if len(lines) > 0 {
		b.WriteString(strings.Join(lines, "\n") + "\n")
	}
	b.WriteString("}\n\nfunc (j " + job.Name + ") Handle(ctx context.Context) error {\n\treturn nil\n}\n")
	return gofmt("jobs/"+job.Name+".go", b.String())
}

func jobList(jobs []inventory.Job) ([]byte, error) {
	var b strings.Builder
	b.WriteString("package jobs\n\nvar All = []any{\n")
	for _, job := range jobs {
		b.WriteString("\t" + job.Name + "{},\n")
	}
	b.WriteString("}\n")
	return gofmt("jobs/jobs.go", b.String())
}

func writeImports(b *strings.Builder, imports map[string]bool, app []string) {
	var std, third []string
	for path := range imports {
		if strings.Contains(path, ".") {
			third = append(third, path)
			continue
		}
		std = append(std, path)
	}
	sort.Strings(std)
	sort.Strings(third)
	sort.Strings(app)
	if len(std)+len(third)+len(app) == 0 {
		return
	}
	b.WriteString("import (\n")
	for _, path := range std {
		b.WriteString("\t\"" + path + "\"\n")
	}
	if len(std) > 0 && (len(third) > 0 || len(app) > 0) {
		b.WriteString("\n")
	}
	for _, path := range third {
		b.WriteString("\t\"" + path + "\"\n")
	}
	if len(third) > 0 && len(app) > 0 {
		b.WriteString("\n")
	}
	for _, path := range app {
		b.WriteString("\t\"" + path + "\"\n")
	}
	b.WriteString(")\n\n")
}

func modelFor(p *inventory.Project, controller string) string {
	base := names.ShortClass(controller)
	base = strings.TrimSuffix(base, "Controller")
	if p.ModelByName(base) != nil {
		return base
	}
	return ""
}

func routeParam(uri string) string {
	start := strings.LastIndex(uri, "{")
	end := strings.LastIndex(uri, "}")
	if start < 0 || end < start {
		return ""
	}
	name := uri[start+1 : end]
	name = strings.TrimSuffix(name, "?")
	if i := strings.Index(name, ":"); i >= 0 {
		name = name[:i]
	}
	return name
}

func controllerBy(p *inventory.Project, class string) *inventory.Controller {
	short := names.ShortClass(class)
	for i := range p.Controllers {
		if p.Controllers[i].Name == short {
			return &p.Controllers[i]
		}
	}
	return nil
}

func methodBy(c *inventory.Controller, name string) *inventory.Method {
	for i := range c.Methods {
		if c.Methods[i].Name == name {
			return &c.Methods[i]
		}
	}
	return nil
}

func requestFor(p *inventory.Project, method *inventory.Method) *inventory.FormRequest {
	for _, param := range method.Params {
		if fr := p.FormRequestByName(param.Type); fr != nil {
			return fr
		}
	}
	return nil
}

func structName(request string) string {
	name := names.ShortClass(request)
	if strings.HasSuffix(name, "Request") && name != "Request" {
		name = strings.TrimSuffix(name, "Request")
	}
	return name
}

func appendRequest(list []*inventory.FormRequest, fr *inventory.FormRequest) []*inventory.FormRequest {
	for _, have := range list {
		if have.Name == fr.Name {
			return list
		}
	}
	return append(list, fr)
}

func hasFunc(h *handler, name string) bool {
	for _, fn := range h.funcs {
		if fn.name == name {
			return true
		}
	}
	return false
}

func contains(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

func unique(list []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, item := range list {
		if seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}
