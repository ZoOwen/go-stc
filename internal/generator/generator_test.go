package generator

import (
	"os"
	"os/exec"
	"path/filepath"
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

	// Covers every type, SQL keywords, multi-word names and _test-like names.
	for _, args := range [][]string{
		{"products", "name:string", "price:int", "stock:int"},
		{"order_items", "order:int", "desc:text", "weight:float", "is_gift:bool", "image_url:string"},
		{"load_tests", "key:string"},
	} {
		if _, err := AddCRUD(dir, args[0], args[1:]); err != nil {
			t.Fatalf("AddCRUD %v: %v", args, err)
		}
	}
	if _, err := AddCRUD(dir, "product", []string{"name:string"}); err == nil {
		t.Error("AddCRUD overwrote an existing resource")
	}
	if _, err := os.Stat(filepath.Join(dir, "migrations", "003_create_order_items.sql")); err != nil {
		t.Error(err)
	}

	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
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

func TestParseResourceRejects(t *testing.T) {
	tests := map[string][]string{
		"reserved resource": {"users", "name:string"},
		"invalid resource":  {"Pro-ducts", "name:string"},
		"unknown type":      {"products", "name:varchar"},
		"missing type":      {"products", "name"},
		"invalid field":     {"products", "na`me:string"},
		"automatic field":   {"products", "user_id:int"},
		"duplicate field":   {"products", "name:string", "name:text"},
		"no fields":         {"products"},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := parseResource("m", args[0], args[1:]); err == nil {
				t.Error("want an error")
			}
		})
	}
}

func TestInflect(t *testing.T) {
	for _, pair := range [][2]string{
		{"product", "products"}, {"category", "categories"}, {"box", "boxes"},
		{"class", "classes"}, {"status", "statuses"}, {"day", "days"}, {"order_item", "order_items"},
	} {
		for _, in := range pair {
			if s, p := inflect(in); s != pair[0] || p != pair[1] {
				t.Errorf("inflect(%q) = %q, %q; want %q, %q", in, s, p, pair[0], pair[1])
			}
		}
	}
}
