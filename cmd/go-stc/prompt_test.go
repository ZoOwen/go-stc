package main

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zoowen/go-stc/internal/generator"
)

func openProject(t *testing.T) *generator.Project {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "toko")
	if err := generator.NewProject(dir, "toko", "toko"); err != nil {
		t.Fatal(err)
	}
	p, err := generator.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func askCRUD(p *generator.Project, lines ...string) (string, []string, string, error) {
	var out strings.Builder
	in := strings.NewReader(strings.Join(lines, "\n") + "\n")
	table, specs, err := newPrompt(in, ui{out: &out}).askCRUD(p, "")
	return table, specs, out.String(), err
}

func TestAskCRUD(t *testing.T) {
	p := openProject(t)
	if _, err := p.AddCRUD("categories", []string{"name:string"}); err != nil {
		t.Fatal(err)
	}

	table, specs, out, err := askCRUD(p,
		"New Product", "categories", "product", // invalid, taken, valid
		"", "name", "9", "1", "", // a field is needed; bad choice, then string, required by default
		"name", "stock", "int", "n", // duplicate, then type by name, optional
		"category", "6", "1", "y", "1", // required relation, restrict
		"backup_category", "6", "1", "n", "3", // optional relation, set null
		"", "y",
	)
	if err != nil {
		t.Fatalf("err = %v\n%s", err, out)
	}
	want := []string{"name:string", "stock:int?", "category:ref=categories:restrict", "backup_category:ref?=categories:setnull"}
	if table != "products" || !slices.Equal(specs, want) {
		t.Errorf("got %s %q\nwant products %q", table, specs, want)
	}
	for _, s := range []string{"category_id", "to categories, block deletion while in use", "optional"} {
		if !strings.Contains(out, s) {
			t.Errorf("output misses %q:\n%s", s, out)
		}
	}
	if _, err := p.AddCRUD(table, specs); err != nil {
		t.Errorf("AddCRUD rejects the wizard's result: %v", err)
	}
}

func TestAskCRUDWithoutOtherResources(t *testing.T) {
	_, _, out, err := askCRUD(openProject(t), "notes", "body", "2", "y", "", "n")
	if !errors.Is(err, errDeclined) {
		t.Errorf("err = %v, want errDeclined", err)
	}
	if strings.Contains(out, "relation") {
		t.Error("relation offered without any target")
	}
}

func TestAskCRUDInputClosed(t *testing.T) {
	if _, _, _, err := askCRUD(openProject(t), "notes", "body"); !errors.Is(err, errInputClosed) {
		t.Errorf("err = %v, want errInputClosed", err)
	}
}

func TestAskProject(t *testing.T) {
	t.Chdir(t.TempDir())
	in := strings.NewReader("Toko API\ntoko-api\nnot a module\ngithub.com/user/toko-api\n")
	name, module, err := newPrompt(in, ui{out: &strings.Builder{}}).askProject("")
	if err != nil || name != "toko-api" || module != "github.com/user/toko-api" {
		t.Errorf("got %q, %q, %v", name, module, err)
	}
}
