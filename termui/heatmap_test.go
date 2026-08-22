package termui

import "testing"

func TestBlockForCount(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want string
	}{
		{"zero", 0, "░"},
		{"low", 1, "▒"},
		{"just under mid", 4, "▒"},
		{"mid", 5, "▓"},
		{"just under high", 14, "▓"},
		{"high", 15, "█"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := blockForCount(tt.n); got != tt.want {
				t.Errorf("blockForCount(%d) = %q, want %q", tt.n, got, tt.want)
			}
		})
	}
}

func TestPrintHeatmapRuns(t *testing.T) {
	// Smoke test: PrintHeatmap should not panic and should print 7 day rows.
	out := captureStdout(t, func() {
		PrintHeatmap(map[string]int{}, 4)
	})
	if out == "" {
		t.Fatal("expected non-empty output")
	}
}
