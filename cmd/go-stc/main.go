package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/zoowen/go-stc/internal/generator"
)

const blessing = "The Omnissiah approves."

func main() {
	if err := run(os.Args[1:]); err != nil {
		newUI(os.Stderr).fail(err)
		os.Exit(1)
	}
}

func run(args []string) error {
	out := newUI(os.Stdout)
	if len(args) == 0 {
		printHelp(out)
		return nil
	}
	switch args[0] {
	case "help", "-h", "--help":
		printHelp(out)
		return nil
	case "version", "-v", "--version":
		out.printf("go-stc %s\n", version)
		return nil
	case "new":
		return runNew(out, args[1:])
	case "crud":
		return runCrud(out, args[1:])
	default:
		return fmt.Errorf("unknown command %q, run: go-stc help", args[0])
	}
}

func printHelp(out ui) {
	out.banner()

	rows := func(width int, items ...[2]string) {
		for _, it := range items {
			out.printf("  %s  %s\n", out.paint(yellow, fmt.Sprintf("%-*s", width, it[0])), it[1])
		}
	}

	out.printf("%s\n", out.paint(bold, "Usage"))
	out.printf("  go-stc <command> [arguments]\n")

	out.heading("Commands")
	rows(7,
		[2]string{"new", "Create a new project with register, login and /me"},
		[2]string{"crud", "Add a CRUD resource, run inside a generated project"},
		[2]string{"version", "Show the version"},
		[2]string{"help", "Show this help"},
	)
	out.printf("\n  Run new or crud without arguments for interactive mode.\n")

	out.heading("One-line usage")
	out.printf("  go-stc new <name> [-module github.com/user/name]\n")
	out.printf("  go-stc crud <resource> <field:type>...\n")

	out.heading("Field types")
	rows(6,
		[2]string{"string", "Short text, up to 255 characters"},
		[2]string{"text", "Long text"},
		[2]string{"int", "Whole number"},
		[2]string{"float", "Decimal number"},
		[2]string{"bool", "true or false"},
		[2]string{"ref", "Relation to another resource, written as ref=<resource>"},
	)

	out.heading("Modifiers")
	rows(33,
		[2]string{"price:int?", "Optional field"},
		[2]string{"category:ref=categories", "Block deletion while in use"},
		[2]string{"category:ref=categories:cascade", "Delete related data too"},
		[2]string{"category:ref?=categories:setnull", "Clear the relation"},
	)

	out.heading("Examples")
	for _, line := range []string{
		"go-stc new toko-api",
		"cd toko-api",
		"go-stc crud categories name:string",
		"go-stc crud products name:string price:int category:ref=categories",
	} {
		out.printf("  %s\n", out.paint(yellow, line))
	}
}

func runNew(out ui, args []string) error {
	fs := flag.NewFlagSet("new", flag.ExitOnError)
	module := fs.String("module", "", "Go module path (default: the project name)")

	// Accept the flag both before and after the name.
	_ = fs.Parse(args)
	name := fs.Arg(0)
	if fs.NArg() > 1 {
		_ = fs.Parse(fs.Args()[1:])
		if fs.NArg() > 0 {
			return fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
		}
	}
	if name == "" {
		out.banner()
		var err error
		if name, *module, err = newPrompt(os.Stdin, out).askProject(*module); err != nil {
			return err
		}
		out.printf("\n")
	}
	if *module == "" {
		*module = name
	}

	if err := generator.NewProject(name, name, *module); err != nil {
		return err
	}
	out.ok("Project %s created", name)
	out.ok(".env filled with a random database password and JWT secret")
	out.printf("     %s\n", out.paint(gray, blessing))

	out.heading("Next steps")
	for _, step := range [][2]string{
		{"cd " + name, ""},
		{"go-stc crud", "Add a CRUD resource (optional)"},
		{"docker compose up -d --build", "Start the API and MySQL"},
	} {
		line := out.paint(yellow, step[0])
		if step[1] != "" {
			line = out.paint(yellow, fmt.Sprintf("%-28s", step[0])) + "  " + step[1]
		}
		out.printf("  %s\n", line)
	}
	return nil
}

func runCrud(out ui, args []string) error {
	project, err := generator.Open(".")
	if err != nil {
		return err
	}

	var name string
	var specs []string
	if len(args) > 0 {
		name, specs = args[0], args[1:]
	}
	interactive := len(specs) == 0
	if interactive {
		out.banner()
		name, specs, err = newPrompt(os.Stdin, out).askCRUD(project, name)
		if errors.Is(err, errDeclined) {
			out.printf("Cancelled. No files were created.\n")
			return nil
		}
		if err != nil {
			return err
		}
		out.printf("\n")
	}

	res, err := project.AddCRUD(name, specs)
	if err != nil {
		return err
	}
	for _, f := range res.Files {
		out.ok("%s", f)
	}
	out.printf("     %s\n", out.paint(gray, blessing))

	out.heading("Endpoint (Bearer token required)")
	out.printf("  /api/v1/%s\n", res.Route)

	out.heading("Migration")
	out.printf("  Migrations only run automatically when the database is first created.\n")
	out.printf("  If it already exists, run this file yourself:\n")
	out.printf("  %s\n", out.paint(yellow, res.Migration))

	if interactive {
		out.heading("Same thing in one line")
		out.printf("  %s\n", out.paint(yellow, "go-stc crud "+name+" "+strings.Join(specs, " ")))
	}
	return nil
}
