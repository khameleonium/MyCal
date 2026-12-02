package color

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	reset   = "\033[0m"
	green   = "\033[32m"
	yellow  = "\033[33m"
	red     = "\033[31m"
	magenta = "\033[35m"
	orange  = "\033[38;5;208m"
	cyan    = "\033[36m"
)

// enabled reports whether ANSI colour codes should be emitted. Colours are
// suppressed when NO_COLOR is set (https://no-color.org) or when stdout is not
// a terminal (e.g. redirected to a file or a pipe).
var enabled = detectColor()

func detectColor() bool {
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

// SetEnabled overrides colour detection (useful for tests).
func SetEnabled(v bool) { enabled = v }

func wrap(code, s string) string {
	if !enabled {
		return s
	}
	return code + s + reset
}

// Green wraps s in green ANSI codes.
func Green(s string) string { return wrap(green, s) }

// Yellow wraps s in yellow ANSI codes.
func Yellow(s string) string { return wrap(yellow, s) }

// Red wraps s in red ANSI codes.
func Red(s string) string { return wrap(red, s) }

// Magenta wraps s in magenta ANSI codes.
func Magenta(s string) string { return wrap(magenta, s) }

// Orange wraps s in orange ANSI codes (256-color).
func Orange(s string) string { return wrap(orange, s) }

// Cyan wraps s in cyan ANSI codes.
func Cyan(s string) string { return wrap(cyan, s) }

// Hex wraps s in 24-bit ANSI foreground color parsed from a #RRGGBB hex string.
func Hex(hex, s string) string {
	if !enabled {
		return s
	}
	h := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(h) != 6 {
		return s
	}
	r, err1 := strconv.ParseUint(h[0:2], 16, 8)
	g, err2 := strconv.ParseUint(h[2:4], 16, 8)
	b, err3 := strconv.ParseUint(h[4:6], 16, 8)
	if err1 != nil || err2 != nil || err3 != nil {
		return s
	}
	return fmt.Sprintf("\033[38;2;%d;%d;%dm%s%s", r, g, b, s, reset)
}
