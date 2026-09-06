package cmd

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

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

// printExamBars renders a proportional bar chart of per-exam coverage — how
// many distinct questions of each exam have been answered at least once —
// with the exam's attempt-based accuracy as trailing text. Coverage is the
// bar because it answers "how much of this exam is left", which accuracy
// alone can't: 63% correct says nothing about whether that came from 5
// questions or 80.
func printExamBars(stats []core.ExamStat) {
	slices.SortFunc(stats, func(a, b core.ExamStat) int { return cmp.Compare(a.ExamID, b.ExamID) })

	seenWidth, totalWidth := 0, 0
	for _, s := range stats {
		seenWidth = max(seenWidth, len(strconv.Itoa(s.QuestionsSeen)))
		totalWidth = max(totalWidth, len(strconv.Itoa(s.TotalQuestions)))
	}

	items := make([]termui.BarItem, len(stats))
	for i, s := range stats {
		// TotalQuestions is 0 only for the "Unknown" bucket — attempts on
		// questions the bank no longer has — where "26/0" would read as a bug.
		detail := fmt.Sprintf("%*d/%-*d questions seen", seenWidth, s.QuestionsSeen, totalWidth, s.TotalQuestions)
		if s.TotalQuestions == 0 {
			detail = fmt.Sprintf("%*d%*s questions seen (no longer in the bank)", seenWidth, s.QuestionsSeen, totalWidth+1, "")
		}
		if s.Answered > 0 {
			detail += fmt.Sprintf("  ·  %.0f%% correct (%d/%d attempts)", s.Accuracy*100, s.Correct, s.Answered)
		}
		items[i] = termui.BarItem{Label: s.ExamID, Fraction: s.Coverage, Detail: detail}
	}
	termui.PrintBars(items, "  (no exams loaded)")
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
