package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/jim-ww/itpec-sensei/core"
	"github.com/jim-ww/itpec-sensei/termui"
)

// hasGenerated reports whether any generated batch is loaded.
func hasGenerated(c *core.Core) bool {
	for _, id := range c.Bank.Exams() {
		if core.IsGenerated(id) {
			return true
		}
	}
	return false
}

// printGeneratedSummary prints the "Generated Subject B" section: its
// numbers come from generated questions only.
func printGeneratedSummary(ctx context.Context, c *core.Core, period core.Period) error {
	s, err := c.GetGeneratedSummary(ctx, period)
	if err != nil {
		return fmt.Errorf("get generated summary: %w", err)
	}
	fmt.Printf("Generated Subject B (period=%s; never mixed with real-question stats, see \"itpec-sensei gen list\")\n\n", period)
	line := fmt.Sprintf("  %d/%d (%.0f%%)", s.Correct, s.Answered, s.Accuracy*100)
	if s.AvgTimeMs > 0 {
		line += fmt.Sprintf("  avg %.1fs, median %.1fs (timed attempts only)", s.AvgTimeMs/1000, s.MedianTimeMs/1000)
	}
	fmt.Println(line)
	fmt.Printf("  review queue: %d question(s)", s.ReviewQueue)
	if s.Assisted > 0 {
		fmt.Printf(" · %d assisted answer(s) not counted", s.Assisted)
	}
	if s.Reported > 0 {
		fmt.Printf(" · %d reported question(s) left out", s.Reported)
	}
	fmt.Println()

	fmt.Println("\n  Per-topic accuracy (generated only):")
	items := make([]termui.BarItem, len(s.Topics))
	for i, t := range s.Topics {
		items[i] = termui.BarItem{Label: t.Topic, Fraction: t.Accuracy, Detail: countDetail(t.Correct, t.Answered)}
	}
	termui.PrintBars(items, "  (no attempts yet)")

	if len(s.Kinds) > 1 {
		fmt.Println("\n  Code (Q1–Q16) and security (Q17–Q20, reviewed, not machine-verified):")
		items = make([]termui.BarItem, len(s.Kinds))
		for i, k := range s.Kinds {
			detail := countDetail(k.Correct, k.Answered)
			if k.AvgTimeMs > 0 {
				detail += fmt.Sprintf(" avg %.0fs", k.AvgTimeMs/1000)
			}
			items[i] = termui.BarItem{Label: k.Tag, Fraction: k.Accuracy, Detail: detail}
		}
		termui.PrintBars(items, "")
	}

	fmt.Println("\n  Arithmetic load and math knowledge (accuracy, average time):")
	items = make([]termui.BarItem, len(s.Arith))
	for i, a := range s.Arith {
		detail := countDetail(a.Correct, a.Answered)
		if a.AvgTimeMs > 0 {
			detail += fmt.Sprintf(" avg %.0fs", a.AvgTimeMs/1000)
		}
		items[i] = termui.BarItem{Label: a.Tag, Fraction: a.Accuracy, Detail: detail}
	}
	termui.PrintBars(items, "  (no attempts yet)")

	fmt.Println("\n  Per-batch coverage (distinct questions seen ÷ questions in the batch):")
	items = make([]termui.BarItem, len(s.Batches))
	for i, b := range s.Batches {
		items[i] = termui.BarItem{Label: b.ExamID, Fraction: b.Coverage, Detail: batchDetail(b)}
	}
	termui.PrintBars(items, "  (no batches imported)")
	return nil
}

// batchDetail is a batch's coverage count, accuracy and calibration flag.
func batchDetail(b core.BatchStat) string {
	d := fmt.Sprintf("(%d/%d)", b.QuestionsSeen, b.TotalQuestions)
	if b.Answered > 0 {
		d += fmt.Sprintf(" acc %.0f%%", b.Accuracy*100)
	}
	if b.ExpectedN > 0 {
		d += fmt.Sprintf(", expected %.0f%%", b.Expected*100)
	}
	if b.Flag != "" {
		d += " — " + b.Flag
	}
	return d
}

// generatedSummary opens the bank and progress store, if question data is
// installed, and returns the generated section; nil without data.
func generatedSummary(ctx context.Context, app *App) (*core.GeneratedSummary, error) {
	if !core.Installed(app.DataDir) {
		return nil, nil
	}
	if app.Core == nil {
		if err := app.setup(ctx); err != nil {
			return nil, err
		}
	}
	return app.Core.GetGeneratedSummary(ctx, core.PeriodAll)
}

// calibrationHint turns batch flags into advice for the next batch.
func calibrationHint(s *core.GeneratedSummary) string {
	if s == nil {
		return ""
	}
	var lines []string
	for _, b := range s.Batches {
		switch b.Flag {
		case core.FlagTooEasy:
			lines = append(lines, fmt.Sprintf("- %s was too easy: %.0f%% correct, while the real FE-B accuracy in its topics predicts %.0f%%. Make this batch harder: more interdependent blanks, distractors that pass the stem example, constraints stated only in prose.", b.ExamID, b.Accuracy*100, b.Expected*100))
		case core.FlagTooHard:
			lines = append(lines, fmt.Sprintf("- %s was too hard: %.0f%% correct, while the real FE-B accuracy in its topics predicts %.0f%%. Make this batch closer to the real exam: shorter traces, clearer stems, fewer three-blank questions.", b.ExamID, b.Accuracy*100, b.Expected*100))
		}
	}
	return strings.Join(lines, "\n")
}
