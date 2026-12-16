package generator

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var (
	identifier = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)

	fieldTypes = map[string]fieldType{
		"string": {Go: "string", SQL: "VARCHAR(255)", Binding: "required,max=255"},
		"text":   {Go: "string", SQL: "TEXT", Binding: "required,max=16000"},
		// Pointers let "required" accept 0 and false.
		"int":   {Go: "int64", SQL: "BIGINT", Binding: "required", Pointer: true},
		"float": {Go: "float64", SQL: "DOUBLE", Binding: "required", Pointer: true},
		"bool":  {Go: "bool", SQL: "BOOLEAN", Binding: "required", Pointer: true},
	}

	reservedFields = map[string]bool{"id": true, "user_id": true, "created_at": true, "updated_at": true}
	// Names whose generated code would collide with the skeleton's.
	reservedResources = map[string]bool{
		"user": true, "auth": true, "health": true, "login": true, "register": true,
		"error": true, "validation": true, "request": true,
	}
)

type fieldType struct {
	Go, SQL, Binding string
	Pointer          bool
}

type field struct {
	Column string
	Name   string
	fieldType
}

type resource struct {
	Module string
	Type   string // OrderItem
	Var    string // orderItem
	Label  string // order item
	File   string // orderitem; no underscore, so never read as _test or _GOOS
	Table  string // order_items
	Route  string // order-items
	Fields []field
}

func parseResource(module, name string, specs []string) (resource, error) {
	if !identifier.MatchString(name) || len(name) > 40 {
		return resource{}, fmt.Errorf("nama resource %q nggak valid: pakai snake_case, maksimal 40 huruf", name)
	}
	singular, plural := inflect(name)
	if reservedResources[singular] {
		return resource{}, fmt.Errorf("nama resource %q udah dipakai template", name)
	}
	if len(specs) == 0 {
		return resource{}, errors.New("minimal satu field, contoh: name:string")
	}

	first, rest, _ := strings.Cut(singular, "_")
	res := resource{
		Module: module,
		Type:   camel(singular),
		Var:    first + camel(rest),
		Label:  strings.ReplaceAll(singular, "_", " "),
		File:   strings.ReplaceAll(singular, "_", ""),
		Table:  plural,
		Route:  strings.ReplaceAll(plural, "_", "-"),
	}

	seen := map[string]bool{}
	for _, spec := range specs {
		column, typ, _ := strings.Cut(spec, ":")
		ft, ok := fieldTypes[typ]
		if !ok {
			return resource{}, fmt.Errorf("field %q: tipe harus string, text, int, float, atau bool (contoh: price:int)", spec)
		}
		if !identifier.MatchString(column) || len(column) > 64 {
			return resource{}, fmt.Errorf("nama field %q nggak valid: pakai snake_case", column)
		}
		if reservedFields[column] {
			return resource{}, fmt.Errorf("field %q udah dibikin otomatis", column)
		}
		goName := camel(column)
		if seen[goName] {
			return resource{}, fmt.Errorf("field %q dobel", column)
		}
		seen[goName] = true
		res.Fields = append(res.Fields, field{Column: column, Name: goName, fieldType: ft})
	}
	return res, nil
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
	case hasAny("sses", "xes", "ches", "shes", "tuses"):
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
