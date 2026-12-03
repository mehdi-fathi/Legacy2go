// Package mapping turns scanned Laravel PHP shapes into Laravel Go expressions.
// It only emits calls that the Laravel Go 0.x docs show. Anything else comes back as a note.
package mapping

import (
	"fmt"
	"strconv"
	"strings"

	"legacy2go/inventory"
	"legacy2go/names"
)

// Field is one validated request field in Go.
type Field struct {
	Name  string
	JSON  string
	Type  string
	Rules []string
	Notes []string
	Model bool
}

// Fields translates a form request into Go struct fields.
func Fields(fr inventory.FormRequest, models []inventory.Model) []Field {
	out := make([]Field, 0, len(fr.Fields))
	for _, src := range fr.Fields {
		out = append(out, translateField(src, models))
	}
	return out
}

func translateField(src inventory.Field, models []inventory.Model) Field {
	ident := strings.NewReplacer(".", "_", "*", "star_", "-", "_").Replace(src.Name)
	f := Field{Name: names.Camel(ident), JSON: src.Name, Type: "string"}
	if strings.Contains(src.Name, ".") || strings.Contains(src.Name, "*") {
		f.Notes = append(f.Notes, src.Name+": nested input becomes a nested struct or a slice, not a flat field")
	}
	nullable := false
	sometimes := false
	for _, rule := range src.Rules {
		name, arg, _ := strings.Cut(rule, ":")
		switch name {
		case "nullable":
			nullable = true
		case "sometimes":
			sometimes = true
		case "string":
			f.Type = "string"
		case "integer", "numeric":
			f.Type = "int64"
		case "boolean":
			f.Type = "bool"
		case "array":
			f.Type = "[]string"
			f.Notes = append(f.Notes, src.Name+": array rule; confirm the element type")
		case "required":
			f.Rules = append(f.Rules, "rule.Required")
		case "email":
			f.Rules = append(f.Rules, "rule.Email")
		case "url", "active_url":
			f.Rules = append(f.Rules, "rule.URL")
			if name == "active_url" {
				f.Notes = append(f.Notes, src.Name+": active_url is emitted as rule.URL")
			}
		case "max", "min", "size":
			if _, err := strconv.Atoi(arg); err != nil {
				f.Notes = append(f.Notes, src.Name+": could not read "+rule)
				continue
			}
			title := strings.ToUpper(name[:1]) + name[1:]
			f.Rules = append(f.Rules, "rule."+title+"("+arg+")")
		case "in":
			parts := splitCSV(arg)
			quoted := make([]string, 0, len(parts))
			for _, part := range parts {
				quoted = append(quoted, strconv.Quote(part))
			}
			if len(quoted) > 0 {
				f.Rules = append(f.Rules, "rule.In("+strings.Join(quoted, ", ")+")")
			}
		case "unique":
			table, column, _ := strings.Cut(arg, ",")
			model := modelByTable(models, table)
			if model == nil {
				f.Notes = append(f.Notes, src.Name+": unique:"+arg+" needs a model before model.Unique can be written")
				continue
			}
			f.Model = true
			f.Rules = append(f.Rules, "model.Unique[models."+model.Name+"]()")
			if column != "" && column != src.Name {
				f.Notes = append(f.Notes, src.Name+": unique column is "+column+"; confirm model.Unique checks that column")
			}
		case "date":
			f.Type = "time.Time"
			f.Notes = append(f.Notes, src.Name+": date rule; the models guide also allows date.Date")
		default:
			if name != "" {
				f.Notes = append(f.Notes, src.Name+": unmapped rule "+rule)
			}
		}
	}
	if nullable && !strings.HasPrefix(f.Type, "*") && !strings.HasPrefix(f.Type, "[]") {
		f.Type = "*" + f.Type
	}
	if sometimes {
		f.Type = "validation.Sometimes[" + f.Type + "]"
	}
	return f
}

func modelByTable(models []inventory.Model, table string) *inventory.Model {
	for i := range models {
		if models[i].Table == table {
			return &models[i]
		}
	}
	return nil
}

func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// ColumnExpr is one schema builder call, without the table receiver.
func ColumnExpr(col inventory.Column) (expr string, notes []string) {
	call, notes, ok := columnCall(col)
	if !ok {
		return "", append(notes, "column "+col.Name+" ("+col.PHPType+") has no mapped schema call")
	}
	var b strings.Builder
	b.WriteString(call)
	if col.Length != "" && (col.PHPType == "string" || col.PHPType == "char") {
		if _, err := strconv.Atoi(col.Length); err == nil {
			b.WriteString(".Length(" + col.Length + ")")
		}
	}
	if col.Unsigned {
		b.WriteString(".Unsigned()")
	}
	if col.Nullable {
		b.WriteString(".Nullable()")
	}
	if lit, ok := defaultLiteral(col.Default); ok {
		b.WriteString(".Default(" + lit + ")")
	} else if strings.TrimSpace(col.Default) != "" {
		notes = append(notes, col.Name+": default "+col.Default+" was not copied; write it in Go if it is not a literal")
	}
	if col.Unique {
		b.WriteString(".Unique()")
	}
	if col.Indexed {
		b.WriteString(".Index()")
	}
	switch {
	case col.References != "" && col.Constrained:
		b.WriteString(".References(" + strconv.Quote(col.References) + ")")
	case col.Constrained:
		b.WriteString(".Constrained()")
	case col.References != "" && isTable(col):
		b.WriteString(".References(" + strconv.Quote(col.References) + ")")
	}
	switch col.OnDelete {
	case "cascade":
		b.WriteString(".CascadeOnDelete()")
	case "null":
		b.WriteString(".NullOnDelete()")
	case "restrict":
		notes = append(notes, col.Name+": restrictOnDelete has no generated call; check the schema guide")
	}
	if col.OnUpdate == "cascade" {
		b.WriteString(".CascadeOnUpdate()")
	}
	if col.UseCurrent {
		b.WriteString(".UseCurrent()")
	}
	return b.String(), notes
}

func isTable(col inventory.Column) bool {
	switch col.PHPType {
	case "foreignId", "foreignUuid", "foreignUlid":
		return true
	default:
		return false
	}
}

func columnCall(col inventory.Column) (string, []string, bool) {
	q := strconv.Quote
	switch col.PHPType {
	case "id":
		return "ID()", nil, true
	case "rememberToken":
		return "RememberToken()", nil, true
	case "string":
		return "String(" + q(col.Name) + ")", nil, true
	case "char":
		return "Char(" + q(col.Name) + ")", nil, true
	case "text":
		return "Text(" + q(col.Name) + ")", nil, true
	case "mediumText":
		return "MediumText(" + q(col.Name) + ")", nil, true
	case "longText":
		return "LongText(" + q(col.Name) + ")", nil, true
	case "tinyText":
		return "TinyText(" + q(col.Name) + ")", nil, true
	case "integer", "unsignedInteger":
		return "Integer(" + q(col.Name) + ")", nil, true
	case "bigInteger", "unsignedBigInteger":
		return "BigInteger(" + q(col.Name) + ")", nil, true
	case "mediumInteger", "unsignedMediumInteger":
		return "MediumInteger(" + q(col.Name) + ")", nil, true
	case "smallInteger", "unsignedSmallInteger":
		return "SmallInteger(" + q(col.Name) + ")", nil, true
	case "tinyInteger", "unsignedTinyInteger":
		return "TinyInteger(" + q(col.Name) + ")", nil, true
	case "increments":
		return "Increments(" + q(or(col.Name, "id")) + ")", nil, true
	case "bigIncrements":
		return "BigIncrements(" + q(or(col.Name, "id")) + ")", nil, true
	case "foreignId":
		return "ForeignID(" + q(col.Name) + ")", nil, true
	case "foreignUuid":
		return "ForeignUUID(" + q(col.Name) + ")", nil, true
	case "foreignUlid":
		return "ForeignULID(" + q(col.Name) + ")", nil, true
	case "boolean":
		return "Boolean(" + q(col.Name) + ")", nil, true
	case "float":
		return "Float(" + q(col.Name) + ")", nil, true
	case "double":
		return "Double(" + q(col.Name) + ")", nil, true
	case "decimal":
		precision := or(col.Precision, "10")
		scale := or(col.Scale, "2")
		note := []string(nil)
		if col.Precision == "" || col.Scale == "" {
			note = append(note, col.Name+": decimal precision was missing; generated as Decimal("+precision+", "+scale+")")
		}
		return "Decimal(" + q(col.Name) + ", " + precision + ", " + scale + ")", note, true
	case "date":
		return "Date(" + q(col.Name) + ")", nil, true
	case "dateTime":
		return "DateTime(" + q(col.Name) + ")", nil, true
	case "timestamp":
		return "Timestamp(" + q(col.Name) + ")", nil, true
	case "time":
		return "Time(" + q(col.Name) + ")", nil, true
	case "json":
		return "JSON(" + q(col.Name) + ")", nil, true
	case "jsonb":
		return "JSONB(" + q(col.Name) + ")", nil, true
	case "uuid":
		return "UUID(" + q(col.Name) + ")", nil, true
	case "ulid":
		return "ULID(" + q(col.Name) + ")", nil, true
	case "year":
		return "Year(" + q(col.Name) + ")", nil, true
	case "ipAddress":
		return "IPAddress(" + q(col.Name) + ")", nil, true
	case "macAddress":
		return "MACAddress(" + q(col.Name) + ")", nil, true
	case "binary":
		return "Binary(" + q(col.Name) + ")", nil, true
	case "enum":
		parts := make([]string, 0, len(col.Enum)+1)
		parts = append(parts, q(col.Name))
		for _, v := range col.Enum {
			parts = append(parts, q(v))
		}
		if len(col.Enum) == 0 {
			return "", []string{col.Name + ": enum has no values"}, false
		}
		return "Enum(" + strings.Join(parts, ", ") + ")", nil, true
	default:
		return "", nil, false
	}
}

func or(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}

func defaultLiteral(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return "", false
	}
	if len(raw) >= 2 && (raw[0] == '\'' || raw[0] == '"') {
		v := raw[1 : len(raw)-1]
		v = strings.ReplaceAll(v, `\'`, `'`)
		v = strings.ReplaceAll(v, `\"`, `"`)
		return strconv.Quote(v), true
	}
	switch raw {
	case "true", "false":
		return raw, true
	}
	if _, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return raw, true
	}
	if _, err := strconv.ParseFloat(raw, 64); err == nil {
		return raw, true
	}
	return "", false
}

// GoType is the model field type for a migration column.
func GoType(col inventory.Column) (typ, importPath string) {
	base := "string"
	switch col.PHPType {
	case "integer", "bigInteger", "mediumInteger", "smallInteger", "tinyInteger",
		"unsignedInteger", "unsignedBigInteger", "unsignedMediumInteger", "unsignedSmallInteger", "unsignedTinyInteger",
		"foreignId", "foreignUlid", "increments", "bigIncrements", "year":
		base = "int64"
	case "boolean":
		base = "bool"
	case "float", "double":
		base = "float64"
	case "decimal":
		return pointer("numeric.Decimal", col.Nullable), "go.laravel.com/numeric"
	case "date", "dateTime", "timestamp":
		base = "time.Time"
		importPath = "time"
	case "uuid", "foreignUuid":
		return pointer("uuid.UUID", col.Nullable), "uuid"
	case "json", "jsonb":
		base = "string"
	case "binary":
		if col.Nullable {
			return "*[]byte", ""
		}
		return "[]byte", ""
	default:
		base = "string"
	}
	if importPath == "" && base == "time.Time" {
		importPath = "time"
	}
	return pointer(base, col.Nullable), importPath
}

func pointer(typ string, nullable bool) string {
	if nullable {
		return "*" + typ
	}
	return typ
}

// CastType maps an Eloquent cast when no migration column is available.
func CastType(cast string) (typ, importPath string, nullable bool) {
	cast = strings.TrimSpace(cast)
	nullable = strings.HasPrefix(cast, "immutable_") || strings.Contains(cast, "datetime") || strings.Contains(cast, "date")
	switch {
	case strings.Contains(cast, "datetime"), strings.Contains(cast, "timestamp"), cast == "date":
		return "time.Time", "time", true
	case cast == "bool", cast == "boolean":
		return "bool", "", false
	case cast == "int", cast == "integer", cast == "real", cast == "float", cast == "double":
		if cast == "float" || cast == "double" || cast == "real" {
			return "float64", "", false
		}
		return "int64", "", false
	case cast == "array", cast == "json", cast == "collection", cast == "object":
		return "string", "", false
	default:
		return "string", "", false
	}
}

// RelationLine is a model struct field for one Eloquent relation.
// ok is false when the related model is not in the inventory.
func RelationLine(rel inventory.Relation, known func(string) bool) (line, note string, ok bool) {
	if strings.HasPrefix(rel.Kind, "morph_") {
		return "", "relation " + rel.Method + " is polymorphic (" + rel.Kind + "); set the model tag from the relationships guide", false
	}
	if rel.Related == "" || !known(rel.Related) {
		return "", "relation " + rel.Method + " points at " + rel.Related + ", which was not found; add that model, then add the field", false
	}
	jsonName := names.Snake(rel.Method)
	goName := names.Camel(rel.Method)
	tag := rel.Kind
	if rel.ForeignKey != "" && rel.ForeignKey != conventionalKey(rel) {
		tag += ",foreign_key=" + rel.ForeignKey
	}
	var typ string
	switch rel.Kind {
	case "has_many", "belongs_to_many", "has_many_through":
		typ = "[]" + rel.Related
	default:
		typ = "*" + rel.Related
	}
	line = fmt.Sprintf("%s %s `json:%q model:%q`", goName, typ, jsonName+",omitzero", tag)
	return line, "", true
}

// JobField is one field of a queued job struct.
type JobField struct {
	Line   string
	Import string
	Model  bool
	Note   string
}

// JobFields maps constructor properties onto a Laravel Go job struct.
func JobFields(props []inventory.Property, known func(string) bool) []JobField {
	out := make([]JobField, 0, len(props))
	for _, prop := range props {
		name := names.Camel(prop.Name)
		if prop.Type != "" && known(prop.Type) {
			out = append(out, JobField{
				Line:  fmt.Sprintf("%s models.%s `queue:\"model\"`", name, prop.Type),
				Model: true,
			})
			continue
		}
		switch prop.Type {
		case "", "string", "Stringable":
			out = append(out, JobField{Line: name + " string"})
		case "int", "integer", "int64":
			out = append(out, JobField{Line: name + " int64"})
		case "bool", "boolean":
			out = append(out, JobField{Line: name + " bool"})
		case "float", "double", "float64":
			out = append(out, JobField{Line: name + " float64"})
		case "array":
			out = append(out, JobField{Line: name + " []string", Note: prop.Name + ": PHP array; confirm the element type"})
		case "Carbon", "CarbonImmutable", "DateTime", "DateTimeInterface":
			out = append(out, JobField{Line: name + " time.Time", Import: "time", Note: prop.Name + ": date value; read it with date.Now or time parsing, not Carbon"})
		default:
			out = append(out, JobField{Note: prop.Name + " (" + prop.Type + ") was not copied onto the job; map it by hand"})
		}
	}
	return out
}

func conventionalKey(rel inventory.Relation) string {
	if rel.Kind == "belongs_to" {
		return names.Snake(rel.Method) + "_id"
	}
	return ""
}
