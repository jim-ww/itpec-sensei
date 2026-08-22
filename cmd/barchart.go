package cmd

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/jim-ww/itpec-sensei/core"
	"github.com/jim-ww/itpec-sensei/termui"
)

// printTopicBarsByPart renders per-topic accuracy as three bar charts, one
// each for AM topics, PM topics, and topics with no single-part association
// (see Bank.TopicsByPart), so unrelated AM/PM topics aren't lumped together.
func printTopicBarsByPart(stats []core.TopicStat, amTopics, pmTopics, otherTopics []string) {
	byTopic := make(map[string]core.TopicStat, len(stats))
	for _, s := range stats {
		byTopic[s.Topic] = s
	}

	fmt.Println("AM:")
	printTopicBarsFor(byTopic, amTopics)
	fmt.Println("PM:")
	printTopicBarsFor(byTopic, pmTopics)
	if len(otherTopics) > 0 {
		fmt.Println("Other:")
		printTopicBarsFor(byTopic, otherTopics)
	}
}

func printTopicBarsFor(byTopic map[string]core.TopicStat, topics []string) {
	var items []termui.BarItem
	for _, t := range topics {
		s, ok := byTopic[t]
		if !ok {
			continue
		}
		items = append(items, termui.BarItem{Label: s.Topic, Fraction: s.Accuracy, Detail: countDetail(s.Correct, s.Answered)})
	}
	termui.PrintBars(items, "  (no attempts yet)")
}

// printExamBars renders a proportional bar chart of per-exam accuracy.
func printExamBars(stats []core.ExamStat) {
	slices.SortFunc(stats, func(a, b core.ExamStat) int { return cmp.Compare(a.ExamID, b.ExamID) })
	items := make([]termui.BarItem, len(stats))
	for i, s := range stats {
		items[i] = termui.BarItem{Label: s.ExamID, Fraction: s.Accuracy, Detail: countDetail(s.Correct, s.Answered)}
	}
	termui.PrintBars(items, "  (no attempts yet)")
}

// printTagBars renders a bar chart of tag accuracy, in the order given
// (unlike printTopicBars/printExamBars, callers like the "weakest tags"
// section already control the order — e.g. weakest-first — so this doesn't
// re-sort).
func printTagBars(stats []core.TagStat) {
	items := make([]termui.BarItem, len(stats))
	for i, s := range stats {
		items[i] = termui.BarItem{Label: s.Tag, Fraction: s.Accuracy, Detail: countDetail(s.Correct, s.Answered)}
	}
	termui.PrintBars(items, "  (no tags with enough attempts yet)")
}

func countDetail(correct, answered int) string {
	return fmt.Sprintf("(%d/%d)", correct, answered)
}
