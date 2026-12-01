package subjectb

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/jim-ww/itpec-sensei/examdata"
	"github.com/jim-ww/itpec-sensei/pseudo"
)

// CodeTopics are the topics of real FE-B code questions (Q1–Q16).
var CodeTopics = []string{
	"Math & Numbers", "Array Manipulation", "String Processing", "Stack", "Linked List",
	"Math & Data Science", "Sorting", "Binary Search Tree", "Graph Traversal", "Recursion",
	"Queue", "OOP & Inheritance",
}

// Arithmetic-load tags: exactly one per code question.
const (
	ArithNone  = "arith-none"
	ArithLight = "arith-light"
	ArithHeavy = "arith-heavy"
	// SkipCandidate marks an arithmetic question no option of which can be
	// ruled out without calculating.
	SkipCandidate = "skip-candidate"
	// ParityCheck marks a question whose condition is a mod … = 0 check.
	ParityCheck = "parity-check"
	// MathKnowledge marks a question that needs math or domain knowledge
	// the stem does not state (triangle inequality, Pythagoras, series),
	// independent of how much arithmetic it takes.
	MathKnowledge = "math-knowledge"
)

// ArithTags lists the arithmetic-load tags in increasing load.
var ArithTags = []string{ArithNone, ArithLight, ArithHeavy}

// NoCalcHeading starts the explanation section on eliminating options
// without calculating.
const NoCalcHeading = "### Without calculating"

// NoMathHeading starts the explanation of a math-knowledge question: how
// to eliminate options without the math, such as running the stem's
// example through each option.
const NoMathHeading = "### Without the math"

// BasicSlots is the number of opening questions that test basics
// (conditions, loops, arrays) and never need math knowledge.
const BasicSlots = 3

// ArithTag returns the question's arithmetic-load tag, or "".
func ArithTag(tags []string) string {
	for _, t := range tags {
		if slices.Contains(ArithTags, t) {
			return t
		}
	}
	return ""
}

// Difficulty derives a question's difficulty from its type (see
// docs/generated-subject-b.md, Difficulty): parity checks are easy, any
// math is hard, stack/queue/linked list are easy, the rest medium.
func Difficulty(topic string, tags []string) int {
	switch {
	case slices.Contains(tags, ParityCheck):
		return 1
	case slices.Contains(tags, MathKnowledge),
		topic == "Math & Numbers" || topic == "Math & Data Science" ||
			slices.Contains(tags, ArithLight) || slices.Contains(tags, ArithHeavy):
		return 3
	case topic == "Stack" || topic == "Queue" || topic == "Linked List":
		return 1
	}
	return 2
}

var validTypes = []string{examdata.TypeFillProgram, examdata.TypeTrace, examdata.TypeMixed, examdata.TypeCompute}

// oldFormatWords appear in old FE-PM questions, which are never generated.
var oldFormatWords = []string{"subquestion", "sub-question", "answer group for", "answer groups"}

func checkStatic(q *examdata.Question, r *Report) {
	t := q.Text
	if t.Kind != examdata.KindCode {
		r.errorf("kind %q: phase 1 checks code questions only", t.Kind)
		return
	}
	if !slices.Contains(validTypes, t.Type) {
		r.errorf("type %q, expected one of %s", t.Type, strings.Join(validTypes, ", "))
	}
	if len(q.SubAnswers) > 0 || len(q.SimpleAnswer) != 1 {
		r.errorf("answer must be one letter, got %s", string(q.Answer))
	}
	topic := q.Topic()
	if !slices.Contains(CodeTopics, topic) {
		r.errorf("topic %q is not a code topic", topic)
	}
	if t.ArrayBase != nil && *t.ArrayBase != 0 && *t.ArrayBase != 1 {
		r.errorf("arrayBase must be 0 or 1")
	}
	if !strings.Contains(t.Instruction, "answer group") {
		r.errorf("instruction must be the \"From the answer group below, …\" line")
	}
	switch base := indexSentence(t.Instruction); {
	case t.ZeroBased() && base != "0":
		r.errorf("instruction must say the array index starts at 0")
	case !t.ZeroBased() && UsesArrays(t) && base != "1":
		r.errorf("the question uses arrays: instruction must say the array index starts at 1")
	case !UsesArrays(t) && base != "":
		r.warnf("the question uses no arrays: drop the array index sentence from the instruction")
	}
	all := strings.ToLower(t.Instruction + "\n" + stemText(t))
	for _, w := range oldFormatWords {
		if strings.Contains(all, w) {
			r.errorf("old FE-PM shape (%q): only the new Subject B format is generated", w)
		}
	}

	// blanks
	var content strings.Builder
	programs := 0
	for _, b := range t.Blocks {
		if b.Program != "" {
			programs++
			if n := strings.Count(b.Program, "\n") + 1; n > 50 {
				r.errorf("program has %d lines, at most 50", n)
			}
		}
		content.WriteString(blockText(b) + "\n")
	}
	if programs > 1 {
		r.errorf("%d program blocks, at most one", programs)
	}
	if programs == 0 && t.Type != examdata.TypeCompute {
		r.errorf("type %s needs a program block", t.Type)
	}
	found := BlanksIn(content.String())
	if !slices.Equal(found, t.Blanks) {
		r.errorf("blanks %v, but the content has %v (in order of first appearance)", t.Blanks, found)
	}
	if n := len(t.Blanks); n < 1 || n > 3 {
		r.errorf("%d blanks, expected 1 to 3", n)
	}
	inProgram := BlanksIn(t.Program())
	switch t.Type {
	case examdata.TypeFillProgram:
		if len(inProgram) != len(t.Blanks) {
			r.errorf("fill-program: every blank must be in the program")
		}
	case examdata.TypeTrace, examdata.TypeCompute:
		if len(inProgram) > 0 {
			r.errorf("%s: blanks belong in the description, not the program", t.Type)
		}
	case examdata.TypeMixed:
		if len(inProgram) == 0 || len(inProgram) == len(t.Blanks) {
			r.errorf("mixed: blanks must be both in the program and in the description")
		}
	}
	if t.Verify != nil {
		derived := map[string]bool{}
		for _, d := range t.Verify.Derive {
			derived[d.Blank] = true
		}
		for _, b := range t.Blanks {
			if !slices.Contains(inProgram, b) && !derived[b] {
				r.errorf("description blank %s has no derive rule", b)
			}
		}
	}

	checkOptions(q, r)

	// tags, difficulty, explanation
	var arith []string
	for _, tag := range q.Tags {
		if slices.Contains(ArithTags, tag) {
			arith = append(arith, tag)
		}
	}
	if len(arith) != 1 {
		r.errorf("needs exactly one of %s, has %v", strings.Join(ArithTags, ", "), arith)
	}
	tag := ArithTag(q.Tags)
	if tag == ArithNone && (t.Type == examdata.TypeTrace || t.Type == examdata.TypeCompute) && numericFills(t) {
		r.errorf("a %s question with numeric answers cannot be %s", t.Type, ArithNone)
	}
	if slices.Contains(q.Tags, SkipCandidate) && tag == ArithNone {
		r.errorf("%s only applies to %s or %s questions", SkipCandidate, ArithLight, ArithHeavy)
	}
	if slices.Contains(q.Tags, MathKnowledge) {
		if q.ID <= BasicSlots {
			r.errorf("Q1–Q%d test basics: no %s question here", BasicSlots, MathKnowledge)
		}
		if q.Explanation != nil && !strings.HasPrefix(strings.TrimSpace(q.Explanation.Explanation), NoMathHeading) {
			r.errorf("%s question: the explanation must start with a %q section", MathKnowledge, NoMathHeading)
		}
	}
	if want := Difficulty(topic, q.Tags); t.Difficulty != want {
		r.errorf("difficulty %d, the rules give %d", t.Difficulty, want)
	}
	if q.Explanation == nil || strings.TrimSpace(q.Explanation.Explanation) == "" {
		r.errorf("missing explanation")
	} else if (tag == ArithLight || tag == ArithHeavy) && !strings.Contains(q.Explanation.Explanation, NoCalcHeading) {
		r.errorf("%s question: the explanation needs a %q section", tag, NoCalcHeading)
	}
}

var indexSentenceRe = regexp.MustCompile(`array index(?:es)? starts? at ([01])`)

// indexSentence returns the base ("0" or "1") the instruction states for
// array indexes, or "" if it states none.
func indexSentence(instruction string) string {
	if m := indexSentenceRe.FindStringSubmatch(instruction); m != nil {
		return m[1]
	}
	return ""
}

// UsesArrays reports whether the question's program, fills or description
// use arrays (or indexed string access), so the reader needs to know where
// indexes start.
func UsesArrays(t *examdata.Text) bool {
	if t.ZeroBased() || strings.Contains(strings.ToLower(stemText(t)), "array") {
		return true
	}
	src := t.Program()
	for _, o := range t.Options {
		for _, f := range o.Fill {
			src += "\n" + f
		}
	}
	for _, tok := range pseudo.Tokens(src) {
		switch {
		case tok.Kind == pseudo.TokenOperator && (tok.Text == "[" || tok.Text == "{"),
			tok.Kind == pseudo.TokenType && tok.Text == "array",
			tok.Kind == pseudo.TokenIdent && tok.Text == "getChar":
			return true
		}
	}
	return false
}

// checkOptions checks the answer group: 4–10 distinct options labelled
// a, b, … with a fill for every blank, and the answer among them.
func checkOptions(q *examdata.Question, r *Report) {
	t := q.Text
	if n := len(t.Options); n < 4 || n > 10 {
		r.errorf("%d options, expected 4 to 10", n)
	}
	rows := map[string]string{}
	for i, o := range t.Options {
		if want := string(rune('a' + i)); o.Label != want {
			r.errorf("option %d is labelled %q, expected %q", i+1, o.Label, want)
		}
		if len(o.Fill) != len(t.Blanks) {
			r.errorf("option %s fills %d blanks, the question has %d", o.Label, len(o.Fill), len(t.Blanks))
		}
		var key []string
		for _, b := range t.Blanks {
			f, ok := o.Fill[b]
			if !ok || strings.TrimSpace(f) == "" {
				r.errorf("option %s has no fill for %s", o.Label, b)
			}
			key = append(key, strings.Join(strings.Fields(f), " "))
		}
		k := strings.Join(key, "\x00")
		if prev, dup := rows[k]; dup {
			r.errorf("options %s and %s are the same", prev, o.Label)
		}
		rows[k] = o.Label
	}
	if q.SimpleAnswer != "" && t.Option(q.SimpleAnswer) == nil {
		r.errorf("answer %s is not an option", q.SimpleAnswer)
	}
}

// numericFills reports whether every fill of every option is a number or
// a list of numbers.
func numericFills(t *examdata.Text) bool {
	for _, o := range t.Options {
		for _, f := range o.Fill {
			if numberRe.ReplaceAllString(f, "") == f || strings.Trim(numberRe.ReplaceAllString(f, ""), " ,(){}") != "" {
				return false
			}
		}
	}
	return true
}

// blockText returns all text of a block, for finding blanks.
func blockText(b examdata.Block) string {
	parts := []string{b.Para, b.Box, b.Formula, b.Program, b.Figure}
	if caption, lines := b.FigureText(); lines != nil {
		parts = append(parts, caption)
		parts = append(parts, lines...)
	}
	parts = append(parts, b.List...)
	for _, tb := range []*examdata.Table{b.Table, b.Functions} {
		if tb != nil {
			parts = append(parts, tb.Caption, strings.Join(tb.Header, " "))
			for _, row := range tb.Rows {
				parts = append(parts, strings.Join(row, " "))
			}
		}
	}
	if ct := b.ClassTable; ct != nil {
		for _, rows := range [][][]string{ct.Members, ct.Constructors, ct.Methods} {
			for _, row := range rows {
				parts = append(parts, strings.Join(row, " "))
			}
		}
	}
	return strings.Join(parts, "\n")
}

// Describe formats a report for the terminal.
func (r *Report) Describe() string {
	var sb strings.Builder
	status := "ok"
	if !r.OK() {
		status = "FAIL"
	}
	fmt.Fprintf(&sb, "q%d %s\n", r.ID, status)
	for _, e := range r.Errors {
		fmt.Fprintf(&sb, "  error: %s\n", e)
	}
	for _, w := range r.Warnings {
		fmt.Fprintf(&sb, "  warning: %s\n", w)
	}
	for _, o := range r.Options {
		if o.Matches {
			fmt.Fprintf(&sb, "  %s) matches\n", o.Label)
		} else {
			fmt.Fprintf(&sb, "  %s) %s\n", o.Label, o.Reason)
		}
	}
	return sb.String()
}
