package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/zoowen/go-stc/internal/generator"
)

const usage = `go-stc: generator REST API Go (Gin + MySQL + JWT)

Bikin project baru (register, login, /me):
  go-stc new <nama> [-module github.com/user/nama]

Nambah CRUD, jalanin di dalam folder project hasil generate:
  go-stc crud <resource> <field:tipe>...

Tipe field: string, text, int, float, bool

Contoh:
  go-stc new toko-api
  cd toko-api
  go-stc crud products name:string price:int stock:int
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Print(usage)
		return nil
	}
	switch args[0] {
	case "new":
		return runNew(args[1:])
	case "crud":
		return runCrud(args[1:])
	default:
		return fmt.Errorf("command %q nggak dikenal, cek: go-stc help", args[0])
	}
}

func runNew(args []string) error {
	fs := flag.NewFlagSet("new", flag.ExitOnError)
	module := fs.String("module", "", "module path Go (default: nama project)")

	// Accept the flag both before and after the name.
	_ = fs.Parse(args)
	name := fs.Arg(0)
	if fs.NArg() > 1 {
		_ = fs.Parse(fs.Args()[1:])
		if fs.NArg() > 0 {
			return fmt.Errorf("argumen berlebih: %v", fs.Args())
		}
	}
	if name == "" {
		return fmt.Errorf("nama project wajib diisi, contoh: go-stc new toko-api")
	}
	if *module == "" {
		*module = name
	}

	if err := generator.NewProject(name, name, *module); err != nil {
		return err
	}
	fmt.Printf(`Project %[1]s jadi. File .env udah diisi password DB dan JWT_SECRET acak.

Selanjutnya:
  cd %[1]s
  go-stc crud products name:string price:int stock:int   (opsional)
  docker compose up -d --build
`, name)
	return nil
}

func runCrud(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("format: go-stc crud <resource> <field:tipe>..., contoh: go-stc crud products name:string price:int")
	}
	res, err := generator.AddCRUD(".", args[0], args[1:])
	if err != nil {
		return err
	}
	for _, f := range res.Files {
		fmt.Println("  +", f)
	}
	fmt.Printf(`
CRUD siap (butuh Bearer token): /api/v1/%s

Migration cuma jalan otomatis waktu database pertama kali dibikin.
Kalau database-nya udah ada, jalanin sendiri: %s
`, res.Route, res.Migration)
	return nil
}
