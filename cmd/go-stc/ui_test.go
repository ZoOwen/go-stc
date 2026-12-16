package main

import (
	"strings"
	"testing"
)

func TestBannerFitsConsole(t *testing.T) {
	var out strings.Builder
	ui{out: &out}.banner()
	if strings.Contains(out.String(), "\x1b") {
		t.Error("plain banner contains escape codes")
	}
	for _, line := range strings.Split(out.String(), "\n") {
		if len(line) >= 80 {
			t.Errorf("line is %d columns, want under 80: %s", len(line), line)
		}
		for _, r := range line {
			if r > 126 {
				t.Errorf("non-ASCII character %q", r)
			}
		}
	}
}

func TestPaint(t *testing.T) {
	if got := (ui{color: true}).paint(red, "x"); got != "\x1b[31mx\x1b[0m" {
		t.Errorf("colored = %q", got)
	}
	if got := (ui{}).paint(red, "x"); got != "x" {
		t.Errorf("plain = %q", got)
	}
}
