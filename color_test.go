package gcolor_test

import (
	"strings"
	"testing"

	"github.com/portfolio/gcolor"
)

func TestBasicColors(t *testing.T) {
	cases := map[string]struct {
		fn     func(string) string
		expect string
	}{
		"red":    {gcolor.Red, "\x1b[31m"},
		"green":  {gcolor.Green, "\x1b[32m"},
		"yellow": {gcolor.Yellow, "\x1b[33m"},
	}
	for name, tc := range cases {
		out := tc.fn("hi")
		if !strings.HasPrefix(out, tc.expect) {
			t.Fatalf("%s: expected prefix %q in %q", name, tc.expect, out)
		}
		if !strings.HasSuffix(out, "hi\x1b[0m") {
			t.Fatalf("%s: missing reset suffix: %q", name, out)
		}
	}
}

func TestBoldAndUnderline(t *testing.T) {
	out := gcolor.Bold().String("x")
	if !strings.Contains(out, "\x1b[1;") && !strings.HasPrefix(out, "\x1b[1m") {
		t.Fatalf("expected bold code, got %q", out)
	}
	out = gcolor.Underline().String("x")
	if !strings.Contains(out, "\x1b[4m") {
		t.Fatalf("expected underline code, got %q", out)
	}
}

func TestColor256(t *testing.T) {
	out := gcolor.Color256(196).String("alert")
	if want := "\x1b[38;5;196m"; !strings.HasPrefix(out, want) {
		t.Fatalf("256 fg: got %q want prefix %q", out, want)
	}
	out = gcolor.BgColor256(21).String("bg")
	if want := "\x1b[48;5;21m"; !strings.HasPrefix(out, want) {
		t.Fatalf("256 bg: got %q want prefix %q", out, want)
	}
}

func TestTruecolor(t *testing.T) {
	out := gcolor.RGB(255, 128, 0).String("orange")
	if want := "\x1b[38;2;255;128;0m"; !strings.HasPrefix(out, want) {
		t.Fatalf("truecolor fg: got %q want prefix %q", out, want)
	}
	out = gcolor.BgRGB(10, 20, 30).String("bg")
	if want := "\x1b[48;2;10;20;30m"; !strings.HasPrefix(out, want) {
		t.Fatalf("truecolor bg: got %q want prefix %q", out, want)
	}
}

func TestPaintCombinesStyles(t *testing.T) {
	out := gcolor.Paint("ok", gcolor.Bold(), gcolor.Color256(82))
	if !strings.Contains(out, "1") || !strings.Contains(out, "38;5;82") {
		t.Fatalf("combined paint missing attrs: %q", out)
	}
}

func TestStrip(t *testing.T) {
	colored := gcolor.Green("plain")
	if gcolor.Strip(colored) != "plain" {
		t.Fatalf("strip failed: %q", gcolor.Strip(colored))
	}
}

func TestNewBuilder(t *testing.T) {
	style := gcolor.New(gcolor.WithBold(), gcolor.FG(35))
	out := style.String("m")
	if !strings.Contains(out, "1") || !strings.Contains(out, "35") {
		t.Fatalf("builder style: %q", out)
	}
}
