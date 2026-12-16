package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/zoowen/go-stc/internal/generator"
)

var errInputClosed = errors.New("input berhenti, nggak ada file yang dibikin")

type option struct{ value, label string }

var typeOptions = []option{
	{"string", "string   teks pendek, maks 255 huruf"},
	{"text", "text     teks panjang"},
	{"int", "int      angka bulat"},
	{"float", "float    angka desimal"},
	{"bool", "bool     true / false"},
}

var onDeleteLabels = map[string]string{
	"RESTRICT": "tolak hapus selama dipakai",
	"CASCADE":  "ikut kehapus",
	"SET NULL": "jadi kosong kalau dihapus",
}

// prompt asks questions until it gets valid answers.
type prompt struct {
	in  *bufio.Scanner
	out io.Writer
}

func newPrompt(in io.Reader, out io.Writer) *prompt {
	return &prompt{in: bufio.NewScanner(in), out: out}
}

func (p *prompt) printf(format string, args ...any) {
	fmt.Fprintf(p.out, format, args...)
}

func (p *prompt) ask(question string) (string, error) {
	p.printf("%s", question)
	if !p.in.Scan() {
		p.printf("\n")
		if err := p.in.Err(); err != nil {
			return "", err
		}
		return "", errInputClosed
	}
	return strings.TrimSpace(p.in.Text()), nil
}

// askValid repeats the question until check accepts the answer.
func (p *prompt) askValid(question, indent string, check func(string) error) (string, error) {
	for {
		answer, err := p.ask(question)
		if err != nil {
			return "", err
		}
		if err := check(answer); err != nil {
			p.printf("%s! %v\n", indent, err)
			continue
		}
		return answer, nil
	}
}

func (p *prompt) confirm(question string) (bool, error) {
	for {
		answer, err := p.ask(question + " (Y/n): ")
		if err != nil {
			return false, err
		}
		switch strings.ToLower(answer) {
		case "", "y", "ya", "yes":
			return true, nil
		case "n", "no", "nggak", "tidak":
			return false, nil
		}
		p.printf("  ! jawab y atau n\n")
	}
}

// choose accepts an option's number or its value.
func (p *prompt) choose(title string, options []option) (string, error) {
	p.printf("  %s:\n", title)
	for i, o := range options {
		p.printf("    %d) %s\n", i+1, o.label)
	}
	for {
		answer, err := p.ask("  Pilih: ")
		if err != nil {
			return "", err
		}
		if n, err := strconv.Atoi(answer); err == nil && n >= 1 && n <= len(options) {
			return options[n-1].value, nil
		}
		for _, o := range options {
			if answer == o.value {
				return o.value, nil
			}
		}
		p.printf("  ! pilih angka 1 sampai %d\n", len(options))
	}
}

func (p *prompt) askProject(module string) (string, string, error) {
	name, err := p.askValid("Nama project (contoh: toko-api): ", "  ", func(s string) error {
		if err := generator.CheckName(s); err != nil {
			return err
		}
		if _, err := os.Stat(s); err == nil {
			return fmt.Errorf("folder %s udah ada", s)
		}
		return nil
	})
	if err != nil || module != "" {
		return name, module, err
	}
	module, err = p.askValid(fmt.Sprintf("Module Go, contoh github.com/user/%s (Enter = %s): ", name, name), "  ", func(s string) error {
		if s == "" {
			return nil
		}
		return generator.CheckModule(s)
	})
	return name, module, err
}

// askCRUD returns the same name and field specs the one-line command takes.
// ok is false when the user declines the summary.
func (p *prompt) askCRUD(project *generator.Project, name string) (table string, specs []string, ok bool, err error) {
	check := func(s string) error {
		t, err := project.CheckResource(s)
		if err == nil {
			table = t
		}
		return err
	}
	if name != "" {
		err = check(name)
	} else {
		_, err = p.askValid("Nama resource (contoh: products): ", "  ", check)
	}
	if err != nil {
		return "", nil, false, err
	}

	for {
		p.printf("\nField %d\n", len(specs)+1)
		spec, err := p.askField(project, table, specs)
		if err != nil {
			return "", nil, false, err
		}
		if spec == "" {
			break
		}
		// A relation's final column name is only known once it is complete.
		if _, err := project.ParseFields(table, append(specs[:len(specs):len(specs)], spec)); err != nil {
			p.printf("  ! %v, ulangi field ini\n", err)
			continue
		}
		specs = append(specs, spec)
	}

	fields, err := project.ParseFields(table, specs)
	if err != nil {
		return "", nil, false, err
	}
	p.printSummary(table, fields)
	ok, err = p.confirm("\nBikin sekarang?")
	return table, specs, ok, err
}

// askField returns "" when the user has no more fields to add.
func (p *prompt) askField(project *generator.Project, table string, specs []string) (string, error) {
	question := "  Nama (Enter kalau udah selesai): "
	if len(specs) == 0 {
		question = "  Nama (contoh: name): "
	}
	name, err := p.askValid(question, "  ", func(s string) error {
		if s == "" {
			if len(specs) == 0 {
				return errors.New("minimal satu field")
			}
			return nil
		}
		if strings.Contains(s, ":") {
			return errors.New("cukup namanya aja, tipe ditanya setelah ini")
		}
		_, err := project.ParseFields(table, append(specs[:len(specs):len(specs)], s+":string"))
		return err
	})
	if err != nil || name == "" {
		return "", err
	}

	types := typeOptions
	targets := project.Resources()
	if len(targets) > 0 {
		types = append(types[:len(types):len(types)], option{"ref", "relasi   nyambung ke resource lain"})
	}
	typ, err := p.choose("Tipe", types)
	if err != nil {
		return "", err
	}

	var target string
	if typ == "ref" {
		options := make([]option, len(targets))
		for i, t := range targets {
			options[i] = option{t, t}
		}
		if target, err = p.choose("Nyambung ke", options); err != nil {
			return "", err
		}
	}

	required, err := p.confirm("  Wajib diisi?")
	if err != nil {
		return "", err
	}
	spec := name + ":" + typ
	if !required {
		spec += "?"
	}
	if typ != "ref" {
		return spec, nil
	}

	rules := []option{
		{"restrict", "tolak, selama masih dipakai " + table},
		{"cascade", "hapus juga data " + table + " yang nyambung"},
	}
	if !required {
		rules = append(rules, option{"setnull", "kosongin " + name + " di " + table})
	}
	rule, err := p.choose("Kalau data "+target+" dihapus", rules)
	if err != nil {
		return "", err
	}
	return spec + "=" + target + ":" + rule, nil
}

func (p *prompt) printSummary(table string, fields []generator.Field) {
	width := 0
	for _, f := range fields {
		width = max(width, len(f.Column))
	}
	p.printf("\nRingkasan: %s\n", table)
	for _, f := range fields {
		need, typ, extra := "wajib", f.Type, ""
		if f.Optional {
			need = "opsional"
		}
		if f.Ref != nil {
			typ = "relasi"
			extra = fmt.Sprintf("ke %s, %s", f.Ref.Target.Table, onDeleteLabels[f.Ref.OnDelete])
		}
		p.printf("%s\n", strings.TrimRight(fmt.Sprintf("  %-*s  %-6s  %-8s  %s", width, f.Column, typ, need, extra), " "))
	}
}
