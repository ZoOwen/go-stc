//go:build !windows

package main

import "os"

// enableColor reports whether f is a terminal that supports ANSI styles.
func enableColor(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0 && os.Getenv("TERM") != "dumb"
}
