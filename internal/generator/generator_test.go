package generator

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	gostc "github.com/zoowen/go-stc"
)

func TestGeneratedProjectBuilds(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "toko-api")
	if err := NewProject(dir, "toko-api", "example.com/toko-api"); err != nil {
		t.Fatal(err)
	}
	if err := NewProject(dir, "toko-api", "example.com/toko-api"); err == nil {
		t.Error("NewProject overwrote an existing folder")
	}

	// Covers every type, optional fields, relations, SQL keywords, multi-word
	// names and _test-like names. Reopening checks that targets are found again.
	for _, args := range [][]string{
		{"categories", "name:string"},
		{"excuse", "reason:string"}, // plural can't be reversed by inflect
		{"products", "name:string", "price:int", "stock:int?", "category:ref=categories", "backup_category_id:ref?=category:setnull"},
		{"order_items", "order:int", "desc:text?", "weight:float?", "is_gift:bool?", "image_url:string?", "product:ref=products:cascade", "excuse:ref?=excuses"},
		{"load_tests", "key:string", "done:bool", "ratio:float"},
	} {
		p, err := Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := p.AddCRUD(args[0], args[1:]); err != nil {
			t.Fatalf("AddCRUD %v: %v", args, err)
		}
	}

	p, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := p.Resources(), []string{"categories", "excuses", "load_tests", "order_items", "products"}; !slices.Equal(got, want) {
		t.Errorf("Resources = %v, want %v", got, want)
	}
	if _, err := p.AddCRUD("product", []string{"name:string"}); err == nil {
		t.Error("AddCRUD overwrote an existing resource")
	}
	if _, err := os.Stat(filepath.Join(dir, "migrations", "005_create_order_items.sql")); err != nil {
		t.Error(err)
	}

	err = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(path)
		if strings.Contains(string(b), gostc.Module) {
			t.Errorf("%s still mentions the template module", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	env, err := os.ReadFile(filepath.Join(dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	if s := string(env); !strings.Contains(s, "DB_NAME=toko_api\n") || strings.Contains(s, "JWT_SECRET=\n") || strings.Contains(s, "DB_PASS=\n") {
		t.Error(".env is not filled in")
	}

	for _, args := range [][]string{{"vet", "./..."}, {"test", "./..."}} {
		cmd := exec.Command("go", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go %v: %v\n%s", args, err, out)
		}
	}
	if out, err := exec.Command("gofmt", "-l", dir).CombinedOutput(); err != nil || len(out) > 0 {
		t.Errorf("gofmt -l: %v\n%s", err, out)
	}
}

func TestParseNameRejects(t *testing.T) {
	for _, name := range []string{"", "users", "Products", "pro-ducts", "1st", strings.Repeat("a", 41)} {
		if _, err := parseName(name); err == nil {
			t.Errorf("parseName(%q) succeeded", name)
		}
	}
}

func TestParseFieldsRejects(t *testing.T) {
	targets := map[string]names{"categories": newNames("category", "categories")}
	tests := map[string][]string{
		"no fields":             {},
		"unknown type":          {"name:varchar"},
		"missing type":          {"name"},
		"invalid name":          {"na`me:string"},
		"automatic field":       {"user_id:int"},
		"duplicate field":       {"name:string", "name:text"},
		"target on plain type":  {"name:string=categories"},
		"missing target":        {"category:ref"},
		"unknown target":        {"supplier:ref=suppliers"},
		"unknown rule":          {"category:ref=categories:explode"},
		"setnull when required": {"category:ref=categories:setnull"},
		"relation named user":   {"user:ref=categories"},
		"duplicate relation":    {"category:ref=categories", "category_id:int"},
		"relation name length":  {strings.Repeat("a", 60) + ":ref=categories"},
	}
	for name, specs := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := parseFields("products", specs, targets); err == nil {
				t.Error("want an error")
			}
		})
	}
}

func TestInflect(t *testing.T) {
	for _, pair := range [][2]string{
		{"product", "products"}, {"category", "categories"}, {"box", "boxes"},
		{"class", "classes"}, {"status", "statuses"}, {"bonus", "bonuses"},
		{"warehouse", "warehouses"}, {"day", "days"}, {"order_item", "order_items"},
	} {
		for _, in := range pair {
			if s, p := inflect(in); s != pair[0] || p != pair[1] {
				t.Errorf("inflect(%q) = %q, %q; want %q, %q", in, s, p, pair[0], pair[1])
			}
		}
	}
}
