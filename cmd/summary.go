package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/jim-ww/itpec-sensei/core"
	"github.com/jim-ww/itpec-sensei/termui"
)

// runSummary implements the root command's default action:
// `itpec-sensei [--topic=...] [--tags=...] [--exam=...] [--part=...] [--period=...] [--weakest-tags=N] [--started-exams]`.
func runSummary(ctx context.Context, c *core.Core, scope core.ScopeFilter, period core.Period, weakestTagsLimit int, startedExamsOnly bool) error {
	summary, err := c.GetProgressSummary(ctx, scope, period)
	if err != nil {
		return fmt.Errorf("get progress summary: %w", err)
	}
	topicStats, err := c.GetTopicStats(ctx, scope)
	if err != nil {
		return fmt.Errorf("get topic stats: %w", err)
	}
	amTopics, pmTopics, otherTopics, err := c.ListTopicsByPart(ctx)
	if err != nil {
		return fmt.Errorf("list topics by part: %w", err)
	}
	examStats, err := c.GetExamStats(ctx, scope)
	if err != nil {
		return fmt.Errorf("get exam stats: %w", err)
	}
	var weakestTags []core.TagStat
	if weakestTagsLimit != 0 {
		tagStats, err := c.GetTagStats(ctx, scope)
		if err != nil {
			return fmt.Errorf("get tag stats: %w", err)
		}
		weakestTags = core.WeakestTags(tagStats, weakestTagsLimit, core.MinTagAttempts)
	}

	fmt.Printf("itpec-sensei — progress summary (scope=%s, period=%s)\n\n", scopeLabel(scope), period)
	fmt.Printf("%-22s%d\n", "Answered:", summary.Answered)
	fmt.Printf("%-22s%d day(s) (best: %d)\n", "Streak:", summary.Streak, summary.MaxStreak)
	fmt.Printf("%-22s%d question(s)\n", "Review queue:", summary.ReviewQueue)
	fmt.Printf("%-22s%s (total time spent answering questions, across all sessions)\n", "Total practice time:", formatDuration(time.Duration(summary.TotalTimeMs)*time.Millisecond))
	fmt.Println()

	fmt.Println("By part (correct/answered, accuracy%):")
	if len(summary.PartStats) == 0 {
		fmt.Println("  (no attempts yet)")
	}
	for _, p := range summary.PartStats {
		line := fmt.Sprintf("  %-6s %d/%d (%.0f%%)", partLabel(p.Part), p.Correct, p.Answered, p.Accuracy*100)
		if p.AvgTimeMs > 0 {
			line += fmt.Sprintf("  avg %.1fs, median %.1fs (timed attempts only)", p.AvgTimeMs/1000, p.MedianTimeMs/1000)
		}
		fmt.Println(line)
	}

	fmt.Println("\nActivity (last 12 weeks):")
	termui.PrintHeatmap(summary.Heatmap, 12)

	fmt.Println("\nAccuracy bars below: bar and % are correct \u00f7 answered; (x/y) is correct/answered.")
	fmt.Println("Counts are attempts \u2014 a question answered twice counts twice.")

	fmt.Println("\nPer-topic accuracy:")
	printTopicBarsByPart(topicStats, amTopics, pmTopics, otherTopics)

	if startedExamsOnly {
		examStats = core.StartedExams(examStats)
	}
	fmt.Println("\nPer-exam coverage: bar and % are distinct questions seen \u00f7 questions in the exam,")
	fmt.Println("so a question answered twice still counts once. Accuracy follows as text.")
	if !startedExamsOnly {
		fmt.Println("Exams you haven't started are listed at 0% \u2014 pass --started-exams to hide them.")
	}
	printExamBars(examStats)

	if weakestTagsLimit != 0 {
		fmt.Printf("\nWeakest tags (min. %d attempts", core.MinTagAttempts)
		if weakestTagsLimit > 0 {
			fmt.Printf(", top %d", weakestTagsLimit)
		}
		fmt.Println("):")
		printTagBars(weakestTags)
	}

	if hasGenerated(c) && scope.IsEmpty() {
		fmt.Println()
		if err := printGeneratedSummary(ctx, c, period); err != nil {
			return err
		}
	}

	return nil
}

// formatDuration renders d as "Hh Mm" (or "Mm", or "Ss" once under an hour),
// for display of aggregate time-spent figures. Once d reaches a full day, it
// switches to calendar units instead — "N years, M months", "N weeks, M
// days", etc., down to "N days, M hours" — since "47h 12m" is harder to read
// at a glance than "1 day, 23 hours".
func formatDuration(d time.Duration) string {
	totalHours := int(d.Hours())
	if totalHours < 24 {
		m := int(d.Minutes()) % 60
		if totalHours > 0 {
			return fmt.Sprintf("%dh %dm", totalHours, m)
		}
		if m > 0 {
			return fmt.Sprintf("%dm", m)
		}
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}

	days := totalHours / 24
	hours := totalHours % 24
	years := days / 365
	days %= 365
	months := days / 30
	days %= 30
	weeks := days / 7
	days %= 7

	switch {
	case years > 0:
		return pluralPair(years, "year", months, "month")
	case months > 0:
		return pluralPair(months, "month", weeks, "week")
	case weeks > 0:
		return pluralPair(weeks, "week", days, "day")
	default:
		return pluralPair(days, "day", hours, "hour")
	}
}

// pluralPair renders "N unit1[, M unit2]", omitting the second clause when
// n2 is 0, and pluralizing each unit per its own count.
func pluralPair(n1 int, unit1 string, n2 int, unit2 string) string {
	s := fmt.Sprintf("%d %s", n1, pluralize(unit1, n1))
	if n2 > 0 {
		s += fmt.Sprintf(", %d %s", n2, pluralize(unit2, n2))
	}
	return s
}

func pluralize(unit string, n int) string {
	if n == 1 {
		return unit
	}
	return unit + "s"
}

func partLabel(part string) string {
	switch part {
	case "am":
		return "AM"
	case "pm":
		return "PM"
	default:
		return "Other"
	}
}
