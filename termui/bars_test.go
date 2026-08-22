package termui

import (
	"strings"
	"testing"
)

func TestPrintBarsEmpty(t *testing.T) {
	out := captureStdout(t, func() {
		PrintBars(nil, "  (no attempts yet)")
	})
	if strings.TrimRight(out, "\n") != "  (no attempts yet)" {
		t.Errorf("got %q", out)
	}
}

func TestPrintBars(t *testing.T) {
	out := captureStdout(t, func() {
		PrintBars([]BarItem{
			{Label: "short", Fraction: 1.0},
			{Label: "longerlabel", Fraction: 0.5, Detail: "(1/2)"},
		}, "empty")
	})

	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines: %q", len(lines), out)
	}

	if !strings.Contains(lines[0], "short") || !strings.Contains(lines[0], "100%") {
		t.Errorf("line 0 = %q", lines[0])
	}
	if !strings.Contains(lines[0], strings.Repeat("█", BarWidth)) {
		t.Errorf("line 0 not fully filled: %q", lines[0])
	}

	if !strings.Contains(lines[1], "longerlabel") || !strings.Contains(lines[1], "50%") {
		t.Errorf("line 1 = %q", lines[1])
	}
	if !strings.Contains(lines[1], "(1/2)") {
		t.Errorf("line 1 missing detail: %q", lines[1])
	}
}
