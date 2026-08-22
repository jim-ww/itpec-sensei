package termui

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func captureStdout(t *testing.T, f func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w
	f()
	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatalf("io.Copy: %v", err)
	}
	return buf.String()
}

func TestPrintTable(t *testing.T) {
	out := captureStdout(t, func() {
		PrintTable([]string{"Name", "Score"}, [][]string{
			{"Alice", "100"},
			{"Bob", "5"},
		})
	})

	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want 3: %q", len(lines), out)
	}
	if lines[0] != "Name   Score" {
		t.Errorf("header line = %q", lines[0])
	}
	if lines[1] != "Alice  100" {
		t.Errorf("row 1 = %q", lines[1])
	}
	if lines[2] != "Bob    5" {
		t.Errorf("row 2 = %q", lines[2])
	}
}

func TestPrintTableEmptyRows(t *testing.T) {
	out := captureStdout(t, func() {
		PrintTable([]string{"A", "B"}, nil)
	})
	if strings.TrimRight(out, "\n") != "A  B" {
		t.Errorf("got %q", out)
	}
}
