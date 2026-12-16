// Package generator creates new API projects and adds CRUD resources to them.
package generator

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	gostc "github.com/zoowen/go-stc"
)

var (
	projectName = regexp.MustCompile(`^[a-z][a-z0-9]*([-_][a-z0-9]+)*$`)
	modulePath  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._~-]*(/[A-Za-z0-9_][A-Za-z0-9._~-]*)*$`)
)

// CheckName reports why a project name can't be used.
func CheckName(name string) error {
	if !projectName.MatchString(name) {
		return fmt.Errorf("invalid project name %q: use lowercase letters, digits, - or _", name)
	}
	return nil
}

// CheckModule reports why a Go module path can't be used.
func CheckModule(module string) error {
	if !modulePath.MatchString(module) {
		return fmt.Errorf("invalid module %q, example: github.com/user/toko-api", module)
	}
	return nil
}

// NewProject writes the API skeleton to dir, which must not exist yet.
func NewProject(dir, name, module string) error {
	if err := CheckName(name); err != nil {
		return err
	}
	if err := CheckModule(module); err != nil {
		return err
	}

	files, err := skeletonFiles(name, module)
	if err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0o755); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("folder %s already exists", dir)
		}
		return err
	}
	for path, content := range files {
		if err := writeNew(filepath.Join(dir, filepath.FromSlash(path)), content); err != nil {
			return err
		}
	}
	return nil
}

func skeletonFiles(name, module string) (map[string]string, error) {
	files := map[string]string{}
	err := fs.WalkDir(gostc.Skeleton, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := gostc.Skeleton.ReadFile(path)
		if err != nil {
			return err
		}
		content := strings.ReplaceAll(string(b), "\r\n", "\n")
		files[path] = strings.ReplaceAll(content, gostc.Module, module)
		return nil
	})
	if err != nil {
		return nil, err
	}

	example := setEnv(files[".env.example"], "DB_NAME", strings.ReplaceAll(name, "-", "_"))
	files[".env.example"] = example
	files[".env"] = setEnv(setEnv(example, "DB_PASS", randomHex(16)), "JWT_SECRET", randomHex(32))
	return files, nil
}

func setEnv(content, key, value string) string {
	return regexp.MustCompile(`(?m)^`+key+`=.*$`).ReplaceAllLiteralString(content, key+"="+value)
}

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b) // never returns an error
	return hex.EncodeToString(b)
}

// writeNew creates a file and fails if it already exists.
func writeNew(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(content)
	return errors.Join(err, f.Close())
}
