package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/zoowen/go-stc/internal/generator"
)

const usage = `go-stc: generator REST API Go (Gin + MySQL + JWT)

Cara gampang, tinggal jawab pertanyaan:
  go-stc new          bikin project baru (register, login, /me)
  go-stc crud         nambah CRUD, jalanin di dalam folder project

Cara satu baris:
  go-stc new <nama> [-module github.com/user/nama]
  go-stc crud <resource> <field:tipe>...

Tipe field:
  string   teks pendek, maks 255 huruf
  text     teks panjang
  int      angka bulat
  float    angka desimal
  bool     true / false
  ref      relasi ke resource lain, format: ref=<resource>

Tambahan:
  price:int?                        tanda ? artinya boleh kosong
  category:ref=categories           category nggak bisa dihapus selama dipakai
  category:ref=categories:cascade   category dihapus, datanya ikut kehapus
  category:ref?=categories:setnull  category dihapus, datanya jadi kosong

Contoh:
  go-stc new toko-api
  cd toko-api
  go-stc crud categories name:string
  go-stc crud products name:string price:int description:text? category:ref=categories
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
		var err error
		if name, *module, err = newPrompt(os.Stdin, os.Stdout).askProject(*module); err != nil {
			return err
		}
	}
	if *module == "" {
		*module = name
	}

	if err := generator.NewProject(name, name, *module); err != nil {
		return err
	}
	fmt.Printf(`
Project %[1]s jadi. File .env udah diisi password DB dan JWT_SECRET acak.

Selanjutnya:
  cd %[1]s
  go-stc crud                    (opsional, nambah CRUD)
  docker compose up -d --build
`, name)
	return nil
}

func runCrud(args []string) error {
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
		var ok bool
		name, specs, ok, err = newPrompt(os.Stdin, os.Stdout).askCRUD(project, name)
		if err != nil {
			return err
		}
		if !ok {
			fmt.Println("Dibatalin, nggak ada file yang dibikin.")
			return nil
		}
	}

	res, err := project.AddCRUD(name, specs)
	if err != nil {
		return err
	}
	fmt.Println()
	for _, f := range res.Files {
		fmt.Println("  +", f)
	}
	fmt.Printf(`
CRUD siap (butuh Bearer token): /api/v1/%s

Migration cuma jalan otomatis waktu database pertama kali dibikin.
Kalau database-nya udah ada, jalanin sendiri: %s
`, res.Route, res.Migration)
	if interactive {
		fmt.Printf("\nVersi satu barisnya:\n  go-stc crud %s %s\n", name, strings.Join(specs, " "))
	}
	return nil
}
