// Package gcolor provides Chalk-like ANSI color helpers for terminal output.
package gcolor

import (
	"fmt"
	"strconv"
	"strings"
)

const reset = "\x1b[0m"

// Style applies foreground color, background, and text attributes.
type Style struct {
	fg      *int
	bg      *int
	bold    bool
	underln bool
}

// Sprintf wraps text with ANSI escape codes.
func (s Style) Sprintf(format string, args ...any) string {
	return s.String(fmt.Sprintf(format, args...))
}

// String wraps text with ANSI escape codes.
func (s Style) String(text string) string {
	var parts []string
	if s.bold {
		parts = append(parts, "1")
	}
	if s.underln {
		parts = append(parts, "4")
	}
	if s.fg != nil {
		parts = append(parts, fgCode(*s.fg))
	}
	if s.bg != nil {
		parts = append(parts, bgCode(*s.bg))
	}
	if len(parts) == 0 {
		return text
	}
	return "\x1b[" + strings.Join(parts, ";") + "m" + text + reset
}

func fgCode(code int) string {
	if code&(1<<24) != 0 {
		return "38;" + rgbSpec(code & 0xffffff)
	}
	if code >= 1000 {
		return fmt.Sprintf("38;5;%d", code-1000)
	}
	return strconv.Itoa(code)
}

func bgCode(code int) string {
	if code&(1<<24) != 0 {
		return "48;" + rgbSpec(code & 0xffffff)
	}
	if code >= 1000 {
		return fmt.Sprintf("48;5;%d", code-1000)
	}
	return strconv.Itoa(code)
}

func rgbSpec(code int) string {
	r := (code >> 16) & 0xff
	g := (code >> 8) & 0xff
	b := code & 0xff
	return fmt.Sprintf("2;%d;%d;%d", r, g, b)
}

func newStyle() Style { return Style{} }

func withFG(code int) Style { s := newStyle(); s.fg = &code; return s }
func withBG(code int) Style { s := newStyle(); s.bg = &code; return s }

// Basic 16-color foreground helpers.
func Black(t string) string   { return withFG(30).String(t) }
func Red(t string) string     { return withFG(31).String(t) }
func Green(t string) string   { return withFG(32).String(t) }
func Yellow(t string) string  { return withFG(33).String(t) }
func Blue(t string) string    { return withFG(34).String(t) }
func Magenta(t string) string { return withFG(35).String(t) }
func Cyan(t string) string    { return withFG(36).String(t) }
func White(t string) string   { return withFG(37).String(t) }

// Bold returns a style with bold enabled.
func Bold() Style { s := newStyle(); s.bold = true; return s }

// Underline returns a style with underline enabled.
func Underline() Style { s := newStyle(); s.underln = true; return s }

// RGB returns a truecolor foreground style.
func RGB(r, g, b uint8) Style {
	code := (1 << 24) | (int(r) << 16) | (int(g) << 8) | int(b)
	return withFG(code)
}

// Color256 returns a 256-color foreground style.
func Color256(n int) Style { return withFG(1000 + n) }

// BgRGB returns a truecolor background style.
func BgRGB(r, g, b uint8) Style {
	code := (1 << 24) | (int(r) << 16) | (int(g) << 8) | int(b)
	return withBG(code)
}

// BgColor256 returns a 256-color background style.
func BgColor256(n int) Style { return withBG(1000 + n) }

// Strip removes ANSI escape sequences from text.
func Strip(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	esc := false
	for i := 0; i < len(s); i++ {
		if esc {
			if s[i] == 'm' {
				esc = false
			}
			continue
		}
		if s[i] == '\x1b' {
			esc = true
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
