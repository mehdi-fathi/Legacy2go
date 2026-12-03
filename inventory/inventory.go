// Package inventory is the picture legacy2go builds of a Laravel PHP application.
package inventory

// Project is everything the scanner could read from one Laravel application.
type Project struct {
	Root            string        `json:"root"`
	Name            string        `json:"name"`
	PHP             string        `json:"php,omitempty"`
	Laravel         string        `json:"laravel,omitempty"`
	Packages        []string      `json:"packages,omitempty"`
	Routes          []Route       `json:"routes,omitempty"`
	Models          []Model       `json:"models,omitempty"`
	Migrations      []Migration   `json:"migrations,omitempty"`
	Controllers     []Controller  `json:"controllers,omitempty"`
	FormRequests    []FormRequest `json:"form_requests,omitempty"`
	Jobs            []Job         `json:"jobs,omitempty"`
	Mailables       []Class       `json:"mailables,omitempty"`
	Events          []Class       `json:"events,omitempty"`
	Listeners       []Class       `json:"listeners,omitempty"`
	Middleware      []Class       `json:"middleware,omitempty"`
	Commands        []Class       `json:"commands,omitempty"`
	Policies        []Class       `json:"policies,omitempty"`
	MiddlewareAlias []Alias       `json:"middleware_aliases,omitempty"`
	Views           []View        `json:"views,omitempty"`
	Seeders         []Class       `json:"seeders,omitempty"`
	Factories       []Class       `json:"factories,omitempty"`
	Notifications   []Class       `json:"notifications,omitempty"`
	Observers       []Class       `json:"observers,omitempty"`
	Enums           []Class       `json:"enums,omitempty"`
	Configs         []Config      `json:"configs,omitempty"`
	EnvKeys         []string      `json:"env_keys,omitempty"`
	Warnings        []string      `json:"warnings,omitempty"`
}

// Route is one HTTP route or broadcast channel registration.
type Route struct {
	File       string   `json:"file"`
	Line       int      `json:"line,omitempty"`
	Kind       string   `json:"kind"`
	Method     string   `json:"method"`
	URI        string   `json:"uri"`
	Action     string   `json:"action"`
	Controller string   `json:"controller,omitempty"`
	Handler    string   `json:"handler,omitempty"`
	Name       string   `json:"name,omitempty"`
	Middleware []string `json:"middleware,omitempty"`
}

// Model is an Eloquent model.
type Model struct {
	Name        string     `json:"name"`
	File        string     `json:"file"`
	Table       string     `json:"table"`
	Fillable    []string   `json:"fillable,omitempty"`
	Casts       []Cast     `json:"casts,omitempty"`
	Hidden      []string   `json:"hidden,omitempty"`
	Relations   []Relation `json:"relations,omitempty"`
	SoftDeletes bool       `json:"soft_deletes,omitempty"`
	Timestamps  bool       `json:"timestamps"`
	Notes       []string   `json:"notes,omitempty"`
}

// Cast is one entry from $casts or casts().
type Cast struct {
	Column string `json:"column"`
	Type   string `json:"type"`
}

// Relation is one Eloquent relationship method.
type Relation struct {
	Method     string `json:"method"`
	Kind       string `json:"kind"`
	Related    string `json:"related"`
	ForeignKey string `json:"foreign_key,omitempty"`
}

// Migration is one file under database/migrations.
type Migration struct {
	File    string        `json:"file"`
	Name    string        `json:"name"`
	Changes []TableChange `json:"changes,omitempty"`
	Notes   []string      `json:"notes,omitempty"`
}

// TableChange is one Schema::create or Schema::table call.
type TableChange struct {
	Action      string    `json:"action"`
	Table       string    `json:"table"`
	Columns     []Column  `json:"columns,omitempty"`
	Indexes     []Index   `json:"indexes,omitempty"`
	Foreigns    []Foreign `json:"foreigns,omitempty"`
	Drops       []string  `json:"drops,omitempty"`
	Renames     []Rename  `json:"renames,omitempty"`
	Timestamps  bool      `json:"timestamps,omitempty"`
	SoftDeletes bool      `json:"soft_deletes,omitempty"`
}

// Column is one column declared on a blueprint.
type Column struct {
	Name        string   `json:"name"`
	PHPType     string   `json:"php_type"`
	Nullable    bool     `json:"nullable,omitempty"`
	Unique      bool     `json:"unique,omitempty"`
	Unsigned    bool     `json:"unsigned,omitempty"`
	Indexed     bool     `json:"indexed,omitempty"`
	Default     string   `json:"default,omitempty"`
	Length      string   `json:"length,omitempty"`
	Precision   string   `json:"precision,omitempty"`
	Scale       string   `json:"scale,omitempty"`
	Enum        []string `json:"enum,omitempty"`
	Constrained bool     `json:"constrained,omitempty"`
	References  string   `json:"references,omitempty"`
	OnDelete    string   `json:"on_delete,omitempty"`
	OnUpdate    string   `json:"on_update,omitempty"`
	UseCurrent  bool     `json:"use_current,omitempty"`
}

// Index is a table-level index or unique constraint.
type Index struct {
	Kind    string   `json:"kind"`
	Columns []string `json:"columns"`
}

// Foreign is an old-style $table->foreign() constraint.
type Foreign struct {
	Column   string `json:"column"`
	Table    string `json:"table,omitempty"`
	On       string `json:"on,omitempty"`
	OnDelete string `json:"on_delete,omitempty"`
	OnUpdate string `json:"on_update,omitempty"`
}

// Rename is $table->renameColumn().
type Rename struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Controller is an HTTP controller and the methods an agent still has to port.
type Controller struct {
	Name    string   `json:"name"`
	File    string   `json:"file"`
	Methods []Method `json:"methods,omitempty"`
	Notes   []string `json:"notes,omitempty"`
}

// Method is one public controller or command method.
type Method struct {
	Name   string   `json:"name"`
	Params []Param  `json:"params,omitempty"`
	Notes  []string `json:"notes,omitempty"`
}

// View is a Blade template or an Inertia page component.
type View struct {
	Name string `json:"name"`
	File string `json:"file"`
	Kind string `json:"kind"`
}

// Config is one PHP config file and the keys declared in it. Values are not kept.
type Config struct {
	File string   `json:"file"`
	Keys []string `json:"keys,omitempty"`
}

// Param is one PHP parameter.
type Param struct {
	Name string `json:"name"`
	Type string `json:"type,omitempty"`
}

// FormRequest is a FormRequest class and the rules() array.
type FormRequest struct {
	Name   string   `json:"name"`
	File   string   `json:"file"`
	Fields []Field  `json:"fields,omitempty"`
	Notes  []string `json:"notes,omitempty"`
}

// Field is one validation field.
type Field struct {
	Name  string   `json:"name"`
	Rules []string `json:"rules,omitempty"`
}

// Job is a queued or synchronous job class.
type Job struct {
	Name       string     `json:"name"`
	File       string     `json:"file"`
	Queued     bool       `json:"queued,omitempty"`
	Properties []Property `json:"properties,omitempty"`
	Notes      []string   `json:"notes,omitempty"`
}

// Property is a constructor dependency stored on a job.
type Property struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// Class is a mailable, event, listener, middleware class, command, or policy.
type Class struct {
	Name    string   `json:"name"`
	File    string   `json:"file"`
	Extends string   `json:"extends,omitempty"`
	Methods []string `json:"methods,omitempty"`
	Detail  string   `json:"detail,omitempty"`
	Notes   []string `json:"notes,omitempty"`
}

// Alias is a route middleware alias from the HTTP kernel or bootstrap/app.php.
type Alias struct {
	Name  string `json:"name"`
	Class string `json:"class"`
	File  string `json:"file"`
}

// ModelByTable returns the model whose table name matches, if one was scanned.
func (p *Project) ModelByTable(table string) *Model {
	for i := range p.Models {
		if p.Models[i].Table == table {
			return &p.Models[i]
		}
	}
	return nil
}

// ModelByName returns the model with that short class name.
func (p *Project) ModelByName(name string) *Model {
	for i := range p.Models {
		if p.Models[i].Name == name {
			return &p.Models[i]
		}
	}
	return nil
}

// FormRequestByName returns the form request with that short class name.
func (p *Project) FormRequestByName(name string) *FormRequest {
	name = trimLeadingSlash(name)
	if i := lastSlash(name); i >= 0 {
		name = name[i+1:]
	}
	for i := range p.FormRequests {
		if p.FormRequests[i].Name == name {
			return &p.FormRequests[i]
		}
	}
	return nil
}

func trimLeadingSlash(s string) string {
	for len(s) > 0 && s[0] == '\\' {
		s = s[1:]
	}
	return s
}

func lastSlash(s string) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '\\' || s[i] == '/' {
			return i
		}
	}
	return -1
}
