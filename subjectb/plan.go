package subjectb

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

// Slot is the plan for one question of a batch.
type Slot struct {
	ID      int
	Topic   string
	Content string
	Type    string
	Blanks  int
	Options int
	Answer  string // the letter the correct option gets
}

type slotTemplate struct {
	topics  []string
	content string
}

// basicsContent is the content of the opening slots: basics that need no
// math knowledge, like the real exams' first questions.
const basicsContent = "basics: if/elseif or boolean conditions, a simple loop over an array, or a short trace of a few assignments; every rule needed is stated in the stem, no math knowledge (no triangle inequality, Pythagoras, primes, series)"

// slotTemplates is the Q1–Q16 layout of the real exams (see
// docs/subject-b-research.md).
var slotTemplates = []slotTemplate{
	{[]string{"Array Manipulation", "Math & Numbers"}, basicsContent},
	{[]string{"Array Manipulation", "Math & Numbers"}, basicsContent},
	{[]string{"Array Manipulation", "Math & Numbers"}, basicsContent},
	{[]string{"Math & Numbers"}, "integer arithmetic: digits (mod 10, integer part of ÷ 10), base conversion, primes, time conversion, formulas with pow/sqrt, bitwise"},
	{[]string{"Math & Numbers"}, "integer arithmetic: digits (mod 10, integer part of ÷ 10), base conversion, primes, time conversion, formulas with pow/sqrt, bitwise"},
	{[]string{"Math & Numbers"}, "integer arithmetic: digits (mod 10, integer part of ÷ 10), base conversion, primes, time conversion, formulas with pow/sqrt, bitwise"},
	{[]string{"Recursion", "String Processing", "Binary Search Tree"}, "a recursive function, or the order of calls between procedures"},
	{[]string{"Stack", "Queue"}, "a stack or queue on an array (index/top pointer), or used only through a class described by a method table"},
	{[]string{"Graph Traversal", "Binary Search Tree"}, "DFS/BFS on an adjacency matrix, or tree recursion with a node class"},
	{[]string{"Linked List"}, "singly, doubly or circular list with a class described by a member-variable table"},
	{[]string{"Sorting"}, "selection, insertion, bubble (with early stop) or counting sort"},
	{[]string{"String Processing", "Array Manipulation"}, "character-array algorithms, searching, hashing"},
	{[]string{"String Processing", "Array Manipulation"}, "character-array algorithms, searching, hashing"},
	{[]string{"Math & Data Science", "Math & Numbers", "String Processing"}, "a formula given in the stem: statistics, similarity, series, Markov chain, text mining, encoding"},
	{[]string{"Math & Data Science", "Math & Numbers", "String Processing"}, "a formula given in the stem: statistics, similarity, series, Markov chain, text mining, encoding"},
	{[]string{"Math & Data Science", "Math & Numbers", "String Processing"}, "a formula given in the stem: statistics, similarity, series, Markov chain, text mining, encoding"},
}

// optionCounts by number of blanks, most common first.
var optionCounts = map[int][]int{
	1: {4, 6, 8, 4, 6, 5, 7},
	2: {4, 6, 8, 9, 6, 8, 4, 10},
	3: {8, 8, 6, 4},
}

// PlanBatch returns the slot plan for batch number n (GEN-000n): topics,
// types, blank and option counts and answer letters, drawn reproducibly
// with n as seed so that every batch differs.
func PlanBatch(n int) []Slot {
	rng := rand.New(rand.NewPCG(uint64(n), 7))
	slots := make([]Slot, len(slotTemplates))

	// 3–4 value-by-running questions, at most one of them mixed or compute
	traceCandidates := []int{1, 2, 3, 5, 6, 7, 8, 9, 14, 15}
	rng.Shuffle(len(traceCandidates), func(i, j int) {
		traceCandidates[i], traceCandidates[j] = traceCandidates[j], traceCandidates[i]
	})
	traces := traceCandidates[:3+rng.IntN(2)]

	// blank counts: four 1-blank, nine 2-blank, three 3-blank
	blanks := []int{1, 1, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2, 2, 3, 3, 3}
	rng.Shuffle(len(blanks), func(i, j int) { blanks[i], blanks[j] = blanks[j], blanks[i] })

	lastMath := slotTemplates[13].topics
	mathOrder := slices.Clone(lastMath)
	rng.Shuffle(len(mathOrder), func(i, j int) { mathOrder[i], mathOrder[j] = mathOrder[j], mathOrder[i] })

	for i, tpl := range slotTemplates {
		id := i + 1
		s := Slot{ID: id, Content: tpl.content, Type: "fill-program", Blanks: blanks[i]}
		switch {
		case id >= 14:
			s.Topic = mathOrder[id-14]
		default:
			s.Topic = tpl.topics[rng.IntN(len(tpl.topics))]
		}
		if slices.Contains(traces, id) {
			s.Type = "trace"
			if id == traces[0] && rng.IntN(3) == 0 {
				s.Type = "mixed"
			}
			if s.Type == "trace" {
				s.Blanks = 1 + rng.IntN(2)
			} else {
				s.Blanks = 2
			}
		}
		counts := optionCounts[s.Blanks]
		s.Options = counts[rng.IntN(len(counts))]
		s.Answer = string(rune('a' + rng.IntN(s.Options)))
		slots[i] = s
	}
	return slots
}

// String formats a slot as one plan line.
func (s Slot) String() string {
	blanks := "1 blank"
	if s.Blanks > 1 {
		blanks = fmt.Sprintf("%d blanks", s.Blanks)
	}
	return fmt.Sprintf("Q%d  %s  %s, %s, %d options, correct option %s) — %s", s.ID, s.Topic, s.Type, blanks, s.Options, s.Answer, s.Content)
}
