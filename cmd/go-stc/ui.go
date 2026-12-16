package main

import (
	"fmt"
	"io"
	"os"
)

const version = "v1.0.0"

// ANSI styles.
const (
	red    = "31"
	green  = "1;32"
	yellow = "33"
	gold   = "1;33"
	cyan   = "36"
	gray   = "90"
	bold   = "1"
)

// ui writes text, styled only when the output is a terminal.
type ui struct {
	out   io.Writer
	color bool
}

func newUI(f *os.File) ui {
	// See https://no-color.org.
	return ui{out: f, color: os.Getenv("NO_COLOR") == "" && enableColor(f)}
}

func (u ui) printf(format string, args ...any) {
	fmt.Fprintf(u.out, format, args...)
}

func (u ui) paint(style, text string) string {
	if !u.color {
		return text
	}
	return "\x1b[" + style + "m" + text + "\x1b[0m"
}

func (u ui) ok(format string, args ...any) {
	u.printf("%s %s\n", u.paint(green, "[OK]"), fmt.Sprintf(format, args...))
}

func (u ui) fail(err error) {
	u.printf("%s %v\n", u.paint(red, "[X]"), err)
}

func (u ui) heading(text string) {
	u.printf("\n%s\n", u.paint(bold, text))
}

type segment struct{ style, text string }

// banner is an original design: half gopher, half machine, inside a cog.
var banner = [][]segment{
	{{red, "      _   ___   _"}},
	{{red, "    _| |_|   |_| |_"}},
	{{red, "   |   "}, {cyan, "_.--"}, {gray, "---._"}, {red, "   |"}, {gold, "                             _"}},
	{{red, "  _|  "}, {cyan, "/    "}, {gray, "|    \\"}, {red, "  |_"}, {gold, "       __ _  ___        ___| |_ ___"}},
	{{red, " |   "}, {cyan, "|  _  "}, {gray, "| .-. |"}, {red, "   |"}, {gold, "     / _` |/ _ \\ _____/ __| __/ __|"}},
	{{red, " |_  "}, {cyan, "| (o) "}, {gray, "| "}, {green, "[+]"}, {gray, " |"}, {red, "  _|"}, {gold, "    | (_| | (_) |_____\\__ \\ || (__"}},
	{{red, "  _| "}, {cyan, "|    (_)"}, {gray, "====|"}, {red, " |_"}, {gold, "      \\__, |\\___/      |___/\\__\\___|"}},
	{{red, " |   "}, {cyan, "|    |_|"}, {gray, "-||-|"}, {red, "   |"}, {gold, "     |___/"}},
	{{red, " |_   "}, {cyan, "\\    "}, {gray, "| == /"}, {red, "   _|"}},
	{{red, "   |   "}, {cyan, "'-._"}, {gray, "|_.-'"}, {red, "   |"}, {bold, "      STANDARD TEMPLATE CONSTRUCT"}},
	{{red, "   |_   _     _   _|"}, {gray, "      Go REST API generator  " + version}},
	{{red, "     |_| |___| |_|"}},
}

func (u ui) banner() {
	u.printf("\n")
	for _, line := range banner {
		for _, s := range line {
			u.printf("%s", u.paint(s.style, s.text))
		}
		u.printf("\n")
	}
	u.printf("\n")
}
