package generator

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

const (
	refType            = "ref"
	maxMySQLIdentifier = 64
)

var (
	identifier = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)

	fieldTypes = map[string]fieldType{
		"string": {Go: "string", SQL: "VARCHAR(255)", Rule: "max=255"},
		"text":   {Go: "string", SQL: "TEXT", Rule: "max=16000"},
		"int":    {Go: "int64", SQL: "BIGINT"},
		"float":  {Go: "float64", SQL: "DOUBLE"},
		"bool":   {Go: "bool", SQL: "BOOLEAN"},
		refType:  {Go: "int64", SQL: "BIGINT"},
	}

	onDeleteRules = map[string]string{"restrict": "RESTRICT", "cascade": "CASCADE", "setnull": "SET NULL"}

	reservedFields = map[string]bool{"id": true, "user_id": true, "created_at": true, "updated_at": true}
	// Names whose generated code would collide with the skeleton's.
	reservedResources = map[string]bool{
		"user": true, "auth": true, "health": true, "login": true, "register": true,
		"error": true, "validation": true, "request": true,
	}
)

type fieldType struct {
	Go, SQL, Rule string
}

// Field is one parsed field spec, such as "price:int?".
type Field struct {
	Column   string
	Name     string // Go name
	Type     string // key of fieldTypes
	Optional bool
	Ref      *Ref // set when Type is "ref"
	fieldType
}

// Ref describes a foreign key to another resource of the same user.
type Ref struct {
	Target   names
	OnDelete string // SQL action
	Repo     string // service field holding the target's repository
}

// ModelType is nullable for optional fields.
func (f Field) ModelType() string {
	if f.Optional {
		return "*" + f.Go
	}
	return f.Go
}

// RequestType uses pointers where nil must differ from a zero value: for
// optional fields, and so that "required" accepts 0 and false.
func (f Field) RequestType() string {
	if f.Optional || f.Go != "string" {
		return "*" + f.Go
	}
	return f.Go
}

// Binding returns the gin validation rules.
func (f Field) Binding() string {
	rule := "required"
	if f.Optional {
		rule = "omitempty"
	}
	if f.Rule != "" {
		rule += "," + f.Rule
	}
	return rule
}

// FromRequest is the expression converting the request value to the model's.
func (f Field) FromRequest() string {
	if f.RequestType() != f.ModelType() {
		return "*req." + f.Name
	}
	return "req." + f.Name
}

// names holds every spelling of a resource name.
type names struct {
	Type  string // OrderItem
	Var   string // orderItem
	Label string // order item
	File  string // orderitem; no underscore, so never read as _test or _GOOS
	Table string // order_items
	Route string // order-items
}

func newNames(singular, plural string) names {
	return names{
		Type:  camel(singular),
		Var:   lowerCamel(singular),
		Label: strings.ReplaceAll(singular, "_", " "),
		File:  strings.ReplaceAll(singular, "_", ""),
		Table: plural,
		Route: strings.ReplaceAll(plural, "_", "-"),
	}
}

type resource struct {
	names
	Module string
	Fields []Field
}

// Refs returns the fields that point to another resource.
func (r resource) Refs() []Field {
	var refs []Field
	for _, f := range r.Fields {
		if f.Ref != nil {
			refs = append(refs, f)
		}
	}
	return refs
}

func parseName(name string) (names, error) {
	if !identifier.MatchString(name) || len(name) > 40 {
		return names{}, fmt.Errorf("invalid resource name %q: use lowercase letters, digits and _ (e.g. order_items), up to 40 characters", name)
	}
	singular, plural := inflect(name)
	if reservedResources[singular] {
		return names{}, fmt.Errorf("resource name %q is reserved by the template", name)
	}
	return newNames(singular, plural), nil
}

// parseFields parses specs of the form name:type[?], or
// name:ref[?]=target[:restrict|cascade|setnull] for relations.
func parseFields(table string, specs []string, targets map[string]names) ([]Field, error) {
	if len(specs) == 0 {
		return nil, errors.New("at least one field is required, e.g. name:string")
	}
	var fields []Field
	seen := map[string]bool{}
	for _, spec := range specs {
		f, err := parseField(table, spec, targets)
		if err != nil {
			return nil, err
		}
		if seen[f.Name] {
			return nil, fmt.Errorf("duplicate field %q", f.Column)
		}
		seen[f.Name] = true
		fields = append(fields, f)
	}
	return fields, nil
}

func parseField(table, spec string, targets map[string]names) (Field, error) {
	column, typ, _ := strings.Cut(spec, ":")
	typ, target, hasTarget := strings.Cut(typ, "=")
	typ, optional := strings.CutSuffix(typ, "?")

	if !identifier.MatchString(column) || len(column) > maxMySQLIdentifier {
		return Field{}, fmt.Errorf("invalid field name %q: use lowercase letters, digits and _ (e.g. unit_price)", column)
	}
	if reservedFields[column] {
		return Field{}, fmt.Errorf("field %q is created automatically", column)
	}
	ft, ok := fieldTypes[typ]
	if !ok {
		return Field{}, fmt.Errorf("field %q: type must be string, text, int, float, bool or ref (e.g. price:int)", spec)
	}
	f := Field{Column: column, Name: camel(column), Type: typ, Optional: optional, fieldType: ft}
	if typ != refType {
		if hasTarget {
			return Field{}, fmt.Errorf("field %q: = is only valid for type ref", spec)
		}
		return f, nil
	}

	target, rule, hasRule := strings.Cut(target, ":")
	if !hasRule {
		rule = "restrict"
	}
	onDelete, ok := onDeleteRules[rule]
	if !ok {
		return Field{}, fmt.Errorf("field %q: delete rule must be restrict, cascade or setnull", spec)
	}
	if rule == "setnull" && !optional {
		return Field{}, fmt.Errorf("field %q: setnull requires an optional field (use ref?)", spec)
	}
	_, plural := inflect(target)
	to, ok := targets[plural]
	if !ok {
		return Field{}, fmt.Errorf("field %q: resource %q does not exist yet, create it first (e.g. category:ref=categories)", spec, target)
	}

	base := strings.TrimSuffix(column, "_id")
	f.Column = base + "_id"
	f.Name = camel(f.Column)
	if reservedFields[f.Column] {
		return Field{}, fmt.Errorf("field %q is created automatically", f.Column)
	}
	if len("idx_"+table+"_"+f.Column) > maxMySQLIdentifier {
		return Field{}, fmt.Errorf("field name %q is too long for a relation", column)
	}
	f.Ref = &Ref{Target: to, OnDelete: onDelete, Repo: lowerCamel(base) + "Repo"}
	return f, nil
}

// inflect accepts a singular or plural English noun and returns both forms.
func inflect(name string) (singular, plural string) {
	hasAny := func(suffixes ...string) bool {
		for _, s := range suffixes {
			if strings.HasSuffix(name, s) {
				return true
			}
		}
		return false
	}
	switch {
	case hasAny("ies") && len(name) > 4:
		return strings.TrimSuffix(name, "ies") + "y", name
	case hasAny("ouses", "auses"):
		return strings.TrimSuffix(name, "s"), name
	case hasAny("sses", "xes", "ches", "shes", "uses"):
		return strings.TrimSuffix(name, "es"), name
	case hasAny("ss", "x", "ch", "sh", "us"):
		return name, name + "es"
	case hasAny("s"):
		return strings.TrimSuffix(name, "s"), name
	case hasAny("y") && !hasAny("ay", "ey", "oy", "uy"):
		return name, strings.TrimSuffix(name, "y") + "ies"
	default:
		return name, name + "s"
	}
}

func camel(snake string) string {
	if snake == "" {
		return ""
	}
	var b strings.Builder
	for _, part := range strings.Split(snake, "_") {
		switch part {
		case "id", "url", "ip":
			b.WriteString(strings.ToUpper(part))
		default:
			b.WriteString(strings.ToUpper(part[:1]) + part[1:])
		}
	}
	return b.String()
}

func lowerCamel(snake string) string {
	first, rest, _ := strings.Cut(snake, "_")
	return first + camel(rest)
}

func (r resource) columns(format string) string {
	parts := make([]string, len(r.Fields))
	for i, f := range r.Fields {
		parts[i] = fmt.Sprintf(format, f.Column)
	}
	return strings.Join(parts, ", ")
}

// ColumnList returns the quoted field columns: `name`, `price`.
func (r resource) ColumnList() string { return r.columns("`%s`") }

// SetList returns the assignments for UPDATE: `name` = ?, `price` = ?.
func (r resource) SetList() string { return r.columns("`%s` = ?") }

// Placeholders returns one ? per field.
func (r resource) Placeholders() string {
	return strings.TrimSuffix(strings.Repeat("?, ", len(r.Fields)), ", ")
}
