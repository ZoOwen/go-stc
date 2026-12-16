package generator

import (
	"embed"
	"errors"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/template"

	gostc "github.com/zoowen/go-stc"
)

const (
	handlersMarker = "// go-stc:handlers"
	routesMarker   = "// go-stc:routes"
)

var (
	//go:embed templates/*.tmpl
	templateFS embed.FS
	templates  = template.Must(template.ParseFS(templateFS, "templates/*.tmpl"))

	moduleLine      = regexp.MustCompile(`(?m)^module\s+"?([^\s"]+)`)
	migrationNumber = regexp.MustCompile(`^(\d+)_`)
	createMigration = regexp.MustCompile(`^\d+_create_([a-z0-9_]+)\.sql$`)
)

// Project is a generated project that resources can be added to.
type Project struct {
	dir       string
	module    string
	resources map[string]names // by table
}

// Result describes what AddCRUD generated.
type Result struct {
	Files     []string
	Route     string
	Migration string
}

// Open reads the generated project at dir.
func Open(dir string) (*Project, error) {
	gomod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return nil, fmt.Errorf("go.mod nggak ketemu, jalanin di dalam folder project: %w", err)
	}
	m := moduleLine.FindSubmatch(gomod)
	if m == nil {
		return nil, errors.New("go.mod nggak punya baris module")
	}
	p := &Project{dir: dir, module: string(m[1]), resources: map[string]names{}}
	if p.module == gostc.Module {
		return nil, errors.New("ini folder template go-stc, bikin project dulu: go-stc new <nama>")
	}

	// Generated code relies on helpers that older skeletons don't have.
	helpers, err := os.ReadFile(p.path("internal/repository/errors.go"))
	if err != nil || !strings.Contains(string(helpers), "ErrInUse") {
		return nil, errors.New("project ini bukan hasil go-stc, atau dibikin pakai versi lama yang belum dukung relasi")
	}

	entries, err := os.ReadDir(p.path("migrations"))
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if m := createMigration.FindStringSubmatch(e.Name()); m != nil && m[1] != "users" {
			if n, ok := p.findResource(m[1]); ok {
				p.resources[n.Table] = n
			}
		}
	}
	return p, nil
}

// findResource recovers a resource's names from its table by looking for the
// repository file, since plurals can't always be reversed reliably.
func (p *Project) findResource(table string) (names, bool) {
	singular, _ := inflect(table)
	for _, s := range []string{singular, strings.TrimSuffix(table, "s"), strings.TrimSuffix(table, "es")} {
		n := newNames(s, table)
		if p.exists("internal/repository/" + n.File + ".go") {
			return n, true
		}
	}
	return names{}, false
}

// Resources lists the tables that relations can point to.
func (p *Project) Resources() []string {
	var tables []string
	for table := range p.resources {
		tables = append(tables, table)
	}
	slices.Sort(tables)
	return tables
}

// CheckResource returns the table name for a new resource, or why the name
// can't be used.
func (p *Project) CheckResource(name string) (string, error) {
	n, err := parseName(name)
	if err != nil {
		return "", err
	}
	if _, ok := p.resources[n.Table]; ok {
		return "", fmt.Errorf("resource %q udah ada", n.Table)
	}
	for _, out := range goOutputs(n) {
		if p.exists(out.path) {
			return "", fmt.Errorf("%s udah ada", out.path)
		}
	}
	return n.Table, nil
}

// ParseFields validates field specs for the given resource.
func (p *Project) ParseFields(name string, specs []string) ([]Field, error) {
	n, err := parseName(name)
	if err != nil {
		return nil, err
	}
	return parseFields(n.Table, specs, p.resources)
}

// AddCRUD generates a user-owned resource and registers its routes.
func (p *Project) AddCRUD(name string, specs []string) (Result, error) {
	if _, err := p.CheckResource(name); err != nil {
		return Result{}, err
	}
	n, err := parseName(name)
	if err != nil {
		return Result{}, err
	}
	fields, err := parseFields(n.Table, specs, p.resources)
	if err != nil {
		return Result{}, err
	}
	res := resource{names: n, Module: p.module, Fields: fields}

	// Render everything before writing anything.
	router, err := updatedRouter(p.path("internal/router/router.go"), res)
	if err != nil {
		return Result{}, err
	}
	migration, err := nextMigration(p.path("migrations"), res.Table)
	if err != nil {
		return Result{}, err
	}
	outputs := append([]output{{"migration.sql.tmpl", migration}}, goOutputs(n)...)
	contents := make([]string, len(outputs))
	for i, out := range outputs {
		if contents[i], err = render(out.tmpl, res); err != nil {
			return Result{}, err
		}
	}

	result := Result{Route: res.Route, Migration: migration}
	for i, out := range outputs {
		if err := writeNew(p.path(out.path), contents[i]); err != nil {
			return Result{}, err
		}
		result.Files = append(result.Files, out.path)
	}
	if err := os.WriteFile(p.path("internal/router/router.go"), router, 0o644); err != nil {
		return Result{}, err
	}
	result.Files = append(result.Files, "internal/router/router.go (route didaftarin)")
	p.resources[n.Table] = n
	return result, nil
}

type output struct{ tmpl, path string }

func goOutputs(n names) []output {
	return []output{
		{"model.go.tmpl", "internal/model/" + n.File + ".go"},
		{"repository.go.tmpl", "internal/repository/" + n.File + ".go"},
		{"service.go.tmpl", "internal/service/" + n.File + ".go"},
		{"handler.go.tmpl", "internal/handler/" + n.File + ".go"},
	}
}

func (p *Project) path(rel string) string {
	return filepath.Join(p.dir, filepath.FromSlash(rel))
}

func (p *Project) exists(rel string) bool {
	_, err := os.Stat(p.path(rel))
	return err == nil
}

func render(name string, res resource) (string, error) {
	var b strings.Builder
	if err := templates.ExecuteTemplate(&b, name, res); err != nil {
		return "", err
	}
	out := strings.ReplaceAll(b.String(), "\r\n", "\n")
	if !strings.HasSuffix(name, ".go.tmpl") {
		return out, nil
	}
	src, err := format.Source([]byte(out))
	if err != nil {
		return "", fmt.Errorf("format %s: %w", name, err)
	}
	return string(src), nil
}

func updatedRouter(path string, res resource) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	src := string(b)
	for _, marker := range []string{handlersMarker, routesMarker} {
		if strings.Count(src, marker) != 1 {
			return nil, fmt.Errorf("router.go harus punya tepat satu komentar %q", marker)
		}
	}

	repos := "repository.New" + res.Type + "Repository(db)"
	for _, f := range res.Refs() {
		repos += ", repository.New" + f.Ref.Target.Type + "Repository(db)"
	}
	handlers := fmt.Sprintf("%[1]sHandler := handler.New%[2]sHandler(service.New%[2]sService(%[3]s))\n\t",
		res.Var, res.Type, repos)
	routes := fmt.Sprintf(`%[1]sRoutes := protected.Group("/%[2]s")
	%[1]sRoutes.GET("", %[1]sHandler.List)
	%[1]sRoutes.POST("", %[1]sHandler.Create)
	%[1]sRoutes.GET("/:id", %[1]sHandler.Get)
	%[1]sRoutes.PUT("/:id", %[1]sHandler.Update)
	%[1]sRoutes.DELETE("/:id", %[1]sHandler.Delete)

	`, res.Var, res.Route)

	src = strings.Replace(src, handlersMarker, handlers+handlersMarker, 1)
	src = strings.Replace(src, routesMarker, routes+routesMarker, 1)
	return format.Source([]byte(src))
}

func nextMigration(dir, table string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	last := 0
	for _, e := range entries {
		if m := migrationNumber.FindStringSubmatch(e.Name()); m != nil {
			if n, err := strconv.Atoi(m[1]); err == nil {
				last = max(last, n)
			}
		}
	}
	return fmt.Sprintf("migrations/%03d_create_%s.sql", last+1, table), nil
}
