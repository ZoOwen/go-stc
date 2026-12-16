package generator

import (
	"embed"
	"errors"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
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
)

// Result describes what AddCRUD generated.
type Result struct {
	Files     []string
	Route     string
	Migration string
}

// AddCRUD generates a user-owned resource in the project at dir and
// registers its routes.
func AddCRUD(dir, name string, fieldSpecs []string) (Result, error) {
	gomod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return Result{}, fmt.Errorf("go.mod nggak ketemu, jalanin di dalam folder project: %w", err)
	}
	m := moduleLine.FindSubmatch(gomod)
	if m == nil {
		return Result{}, errors.New("go.mod nggak punya baris module")
	}
	module := string(m[1])
	if module == gostc.Module {
		return Result{}, errors.New("ini folder template go-stc, bikin project dulu: go-stc new <nama>")
	}

	res, err := parseResource(module, name, fieldSpecs)
	if err != nil {
		return Result{}, err
	}

	// Render and check everything before writing anything.
	routerPath := filepath.Join(dir, "internal", "router", "router.go")
	router, err := updatedRouter(routerPath, res)
	if err != nil {
		return Result{}, err
	}
	migration, err := nextMigration(filepath.Join(dir, "migrations"), res.Table)
	if err != nil {
		return Result{}, err
	}
	outputs := []struct{ tmpl, path string }{
		{"migration.sql.tmpl", "migrations/" + migration},
		{"model.go.tmpl", "internal/model/" + res.File + ".go"},
		{"repository.go.tmpl", "internal/repository/" + res.File + ".go"},
		{"service.go.tmpl", "internal/service/" + res.File + ".go"},
		{"handler.go.tmpl", "internal/handler/" + res.File + ".go"},
	}
	contents := make([]string, len(outputs))
	for i, out := range outputs {
		if _, err := os.Stat(filepath.Join(dir, out.path)); err == nil {
			return Result{}, fmt.Errorf("%s udah ada", out.path)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return Result{}, err
		}
		if contents[i], err = render(out.tmpl, res); err != nil {
			return Result{}, err
		}
	}

	result := Result{Route: res.Route, Migration: "migrations/" + migration}
	for i, out := range outputs {
		if err := writeNew(filepath.Join(dir, out.path), contents[i]); err != nil {
			return Result{}, err
		}
		result.Files = append(result.Files, out.path)
	}
	if err := os.WriteFile(routerPath, router, 0o644); err != nil {
		return Result{}, err
	}
	result.Files = append(result.Files, "internal/router/router.go (route didaftarin)")
	return result, nil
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

	handlers := fmt.Sprintf("%[1]sHandler := handler.New%[2]sHandler(service.New%[2]sService(repository.New%[2]sRepository(db)))\n\t",
		res.Var, res.Type)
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
	return fmt.Sprintf("%03d_create_%s.sql", last+1, table), nil
}
