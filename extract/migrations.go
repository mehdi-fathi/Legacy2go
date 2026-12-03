package extract

import (
	"path/filepath"
	"regexp"
	"strings"

	"legacy2go/inventory"
	"legacy2go/names"
)

// Migration reads one Laravel PHP migration file.
func Migration(src, file string) inventory.Migration {
	clean := stripComments(src)
	base := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	m := inventory.Migration{File: file, Name: base}
	if strings.Contains(clean, "DB::statement") || strings.Contains(clean, "DB::unprepared") {
		m.Notes = append(m.Notes, "raw SQL statement: port it with db.Exec inside the migration, or leave a reviewed schema call")
	}
	c := &cursor{s: clean}
	for c.i < len(c.s) {
		create := strings.Index(c.s[c.i:], "Schema::create")
		alter := strings.Index(c.s[c.i:], "Schema::table")
		next := -1
		action := ""
		switch {
		case create < 0 && alter < 0:
			c.i = len(c.s)
			continue
		case create >= 0 && (alter < 0 || create <= alter):
			next = create
			action = "create"
			c.i += create + len("Schema::create")
		default:
			next = alter
			action = "alter"
			c.i += alter + len("Schema::table")
		}
		_ = next
		if c.peek() != '(' {
			continue
		}
		args, _, ok := c.readParen()
		if !ok {
			continue
		}
		change := parseSchema(action, args)
		if change.Table != "" {
			m.Changes = append(m.Changes, change)
		}
	}
	return m
}

func parseSchema(action, args string) inventory.TableChange {
	parts := splitTop(args)
	change := inventory.TableChange{Action: action}
	if len(parts) == 0 {
		return change
	}
	change.Table, _ = firstString(parts[0])
	body := ""
	if len(parts) > 1 {
		if b, ok := braceBody(parts[1]); ok {
			body = b
		}
	}
	for _, stmt := range splitStatements(body) {
		stmt = strings.TrimSpace(stmt)
		if !strings.Contains(stmt, "$table->") {
			continue
		}
		calls := methodChain(stmt)
		if len(calls) == 0 {
			continue
		}
		applyTableCall(&change, calls)
	}
	return change
}

type call struct {
	name string
	args string
}

func methodChain(stmt string) []call {
	i := strings.Index(stmt, "$table->")
	if i < 0 {
		return nil
	}
	c := &cursor{s: stmt, i: i + len("$table->")}
	var out []call
	for {
		name := c.readIdent()
		if name == "" || c.peek() != '(' {
			break
		}
		args, _, ok := c.readParen()
		if !ok {
			break
		}
		out = append(out, call{name: name, args: args})
		c.skip()
		if c.i+1 >= len(c.s) || c.s[c.i] != '-' || c.s[c.i+1] != '>' {
			break
		}
		c.i += 2
	}
	return out
}

func applyTableCall(change *inventory.TableChange, calls []call) {
	head := calls[0]
	switch head.name {
	case "timestamps", "nullableTimestamps":
		change.Timestamps = true
		return
	case "softDeletes":
		change.SoftDeletes = true
		return
	case "index", "unique":
		cols := columnsOf(head.args)
		if len(cols) > 0 {
			change.Indexes = append(change.Indexes, inventory.Index{Kind: head.name, Columns: cols})
		}
		return
	case "dropColumn":
		change.Drops = append(change.Drops, stringsFrom(head.args)...)
		return
	case "renameColumn":
		parts := splitTop(head.args)
		if len(parts) >= 2 {
			from, ok1 := firstString(parts[0])
			to, ok2 := firstString(parts[1])
			if ok1 && ok2 {
				change.Renames = append(change.Renames, inventory.Rename{From: from, To: to})
			}
		}
		return
	case "foreign":
		change.Foreigns = append(change.Foreigns, foreignOf(calls))
		return
	case "dropForeign", "dropIndex", "dropUnique", "dropPrimary":
		change.Drops = append(change.Drops, head.name)
		return
	}
	col := columnOf(calls)
	if col.PHPType == "" {
		return
	}
	change.Columns = append(change.Columns, col)
}

func columnOf(calls []call) inventory.Column {
	head := calls[0]
	col := inventory.Column{PHPType: head.name}
	args := splitTop(head.args)
	switch head.name {
	case "id":
		col.Name = "id"
	case "rememberToken":
		col.Name = "remember_token"
		col.PHPType = "rememberToken"
	default:
		if len(args) > 0 {
			if name, ok := firstString(args[0]); ok {
				col.Name = name
			}
		}
	}
	switch head.name {
	case "string", "char":
		if len(args) > 1 {
			col.Length = strings.TrimSpace(args[1])
		}
	case "decimal":
		if len(args) > 1 {
			col.Precision = strings.TrimSpace(args[1])
		}
		if len(args) > 2 {
			col.Scale = strings.TrimSpace(args[2])
		}
	case "enum":
		if len(args) > 1 {
			col.Enum = stringsFrom(args[1])
		}
	case "unsignedInteger", "unsignedBigInteger", "unsignedMediumInteger", "unsignedSmallInteger", "unsignedTinyInteger":
		col.Unsigned = true
	}
	for _, mod := range calls[1:] {
		switch mod.name {
		case "nullable":
			col.Nullable = true
		case "unique":
			col.Unique = true
		case "unsigned":
			col.Unsigned = true
		case "index":
			col.Indexed = true
		case "default":
			col.Default = strings.TrimSpace(mod.args)
		case "constrained":
			col.Constrained = true
			if table, ok := firstString(mod.args); ok {
				col.References = table
			}
		case "references":
			if v, ok := firstString(mod.args); ok {
				col.References = v
			}
		case "cascadeOnDelete":
			col.OnDelete = "cascade"
		case "nullOnDelete":
			col.OnDelete = "null"
		case "restrictOnDelete":
			col.OnDelete = "restrict"
		case "cascadeOnUpdate":
			col.OnUpdate = "cascade"
		case "useCurrent", "useCurrentOnUpdate":
			col.UseCurrent = true
		case "comment", "after", "first", "charset", "collation":
		default:
		}
	}
	if col.Name == "" && head.name != "id" && head.name != "rememberToken" {
		return inventory.Column{}
	}
	return col
}

func foreignOf(calls []call) inventory.Foreign {
	f := inventory.Foreign{}
	if cols := stringsFrom(calls[0].args); len(cols) > 0 {
		f.Column = cols[0]
	} else if v, ok := firstString(calls[0].args); ok {
		f.Column = v
	}
	for _, call := range calls[1:] {
		switch call.name {
		case "references":
			f.On, _ = firstString(call.args)
		case "on":
			f.Table, _ = firstString(call.args)
		case "cascadeOnDelete":
			f.OnDelete = "cascade"
		case "nullOnDelete":
			f.OnDelete = "null"
		case "cascadeOnUpdate":
			f.OnUpdate = "cascade"
		}
	}
	return f
}

func columnsOf(args string) []string {
	args = strings.TrimSpace(args)
	if cols := stringsFrom(args); len(cols) > 0 {
		return cols
	}
	if v, ok := firstString(args); ok {
		return []string{v}
	}
	return nil
}

func braceBody(s string) (string, bool) {
	i := strings.Index(s, "{")
	if i < 0 {
		return "", false
	}
	c := &cursor{s: s, i: i}
	inner, _, ok := c.readBalanced('{', '}')
	return inner, ok
}

func splitStatements(s string) []string {
	var parts []string
	start := 0
	depth := 0
	i := 0
	for i < len(s) {
		if s[i] == '\'' || s[i] == '"' {
			i = stringEnd(s, i)
			continue
		}
		switch s[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case ';':
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
		i++
	}
	if strings.TrimSpace(s[start:]) != "" {
		parts = append(parts, s[start:])
	}
	return parts
}

// FuncName is the unexported Go function name for a migration file.
func FuncName(file string) string {
	base := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	base = regexp.MustCompile(`^\d{4}_\d{2}_\d{2}_\d{6}_`).ReplaceAllString(base, "")
	name := names.Unexport(names.Camel(base))
	if name == "" {
		name = "migration"
	}
	if name[0] >= '0' && name[0] <= '9' {
		name = "m" + name
	}
	return name
}
