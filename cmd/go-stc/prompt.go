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

var (
	errInputClosed = errors.New("input closed, no files were created")
	errDeclined    = errors.New("declined")
)

type option struct{ value, label string }

var typeOptions = []option{
	{"string", "string   short text, up to 255 characters"},
	{"text", "text     long text"},
	{"int", "int      whole number"},
	{"float", "float    decimal number"},
	{"bool", "bool     true or false"},
}

var onDeleteLabels = map[string]string{
	"RESTRICT": "block deletion while in use",
	"CASCADE":  "deleted together",
	"SET NULL": "cleared on deletion",
}

// prompt asks questions until it gets valid answers.
type prompt struct {
	ui
	in *bufio.Scanner
}

func newPrompt(in io.Reader, out ui) *prompt {
	return &prompt{ui: out, in: bufio.NewScanner(in)}
}

func (p *prompt) reject(indent string, reason any) {
	p.printf("%s%s\n", indent, p.paint(red, fmt.Sprintf("! %v", reason)))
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
			p.reject(indent, err)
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
		case "", "y", "yes":
			return true, nil
		case "n", "no":
			return false, nil
		}
		p.reject("  ", "answer y or n")
	}
}

// choose accepts an option's number or its value.
func (p *prompt) choose(title string, options []option) (string, error) {
	p.printf("  %s:\n", title)
	for i, o := range options {
		p.printf("    %s %s\n", p.paint(yellow, fmt.Sprintf("%d)", i+1)), o.label)
	}
	for {
		answer, err := p.ask("  Choose: ")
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
		p.reject("  ", fmt.Sprintf("choose a number from 1 to %d", len(options)))
	}
}

func (p *prompt) askProject(module string) (string, string, error) {
	name, err := p.askValid("Project name (e.g. toko-api): ", "  ", func(s string) error {
		if err := generator.CheckName(s); err != nil {
			return err
		}
		if _, err := os.Stat(s); err == nil {
			return fmt.Errorf("folder %s already exists", s)
		}
		return nil
	})
	if err != nil || module != "" {
		return name, module, err
	}
	module, err = p.askValid(fmt.Sprintf("Go module, e.g. github.com/user/%s (Enter for %s): ", name, name), "  ", func(s string) error {
		if s == "" {
			return nil
		}
		return generator.CheckModule(s)
	})
	return name, module, err
}

// askCRUD returns the same name and field specs the one-line command takes.
// It fails with errDeclined when the user declines the summary.
func (p *prompt) askCRUD(project *generator.Project, name string) (table string, specs []string, err error) {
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
		_, err = p.askValid("Resource name (e.g. products): ", "  ", check)
	}
	if err != nil {
		return "", nil, err
	}

	for {
		p.heading(fmt.Sprintf("Field %d", len(specs)+1))
		spec, err := p.askField(project, table, specs)
		if err != nil {
			return "", nil, err
		}
		if spec == "" {
			break
		}
		// A relation's final column name is only known once it is complete.
		if _, err := project.ParseFields(table, append(specs[:len(specs):len(specs)], spec)); err != nil {
			p.reject("  ", fmt.Sprintf("%v, please enter this field again", err))
			continue
		}
		specs = append(specs, spec)
	}

	fields, err := project.ParseFields(table, specs)
	if err != nil {
		return "", nil, err
	}
	p.printSummary(table, fields)
	ok, err := p.confirm("\nCreate now?")
	if err == nil && !ok {
		err = errDeclined
	}
	return table, specs, err
}

// askField returns "" when the user has no more fields to add.
func (p *prompt) askField(project *generator.Project, table string, specs []string) (string, error) {
	question := "  Name (press Enter to finish): "
	if len(specs) == 0 {
		question = "  Name (e.g. name): "
	}
	name, err := p.askValid(question, "  ", func(s string) error {
		if s == "" {
			if len(specs) == 0 {
				return errors.New("at least one field is required")
			}
			return nil
		}
		if strings.Contains(s, ":") {
			return errors.New("enter the name only, the type comes next")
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
		types = append(types[:len(types):len(types)], option{"ref", "relation to another resource"})
	}
	typ, err := p.choose("Type", types)
	if err != nil {
		return "", err
	}

	var target string
	if typ == "ref" {
		options := make([]option, len(targets))
		for i, t := range targets {
			options[i] = option{t, t}
		}
		if target, err = p.choose("Related to", options); err != nil {
			return "", err
		}
	}

	required, err := p.confirm("  Required?")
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
		{"restrict", "block it while " + table + " still use it"},
		{"cascade", "delete the related " + table + " too"},
	}
	if !required {
		rules = append(rules, option{"setnull", "clear " + name + " on the related " + table})
	}
	rule, err := p.choose("When one of "+target+" is deleted", rules)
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
	p.heading("Summary: " + table)
	for _, f := range fields {
		need, typ, extra := "required", f.Type, ""
		if f.Optional {
			need = "optional"
		}
		if f.Ref != nil {
			typ = "relation"
			extra = fmt.Sprintf("to %s, %s", f.Ref.Target.Table, onDeleteLabels[f.Ref.OnDelete])
		}
		p.printf("%s\n", strings.TrimRight(fmt.Sprintf("  %-*s  %-8s  %-8s  %s", width, f.Column, typ, need, extra), " "))
	}
}
