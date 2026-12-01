package subjectb

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jim-ww/itpec-sensei/examdata"
)

func TestCheckRealQuestions(t *testing.T) {
	d := loadTestBatch(t)
	batch, reports := CheckBatch(d)
	assert.Empty(t, batch)
	for _, r := range reports {
		assert.True(t, r.OK(), r.Describe())
		assert.Len(t, r.Matching, 1, r.Describe())
	}
	stack := reports[0]
	assert.Equal(t, "b", stack.Matching[0])
	assert.Contains(t, stack.Options[0].Reason, "returned")
	assert.Contains(t, reports[2].Options[0].Reason, "A is 3, not 1")
}

func TestCheckRejectsWrongAnswer(t *testing.T) {
	d := loadTestBatch(t)
	q := d.Questions[0]
	q.SimpleAnswer = "c"
	r := CheckQuestion(&q)
	assert.Contains(t, r.Errors, "option b matches, but the answer says c")
}

func TestCheckRejectsAmbiguous(t *testing.T) {
	d := loadTestBatch(t)
	q := d.Questions[1]
	q.Text.Verify.Random = nil
	q.Text.Verify.Checks = []examdata.Check{{Call: "sort({1})", Output: "{1}"}}
	r := CheckQuestion(&q)
	require.False(t, r.OK())
	assert.Contains(t, r.Errors[0], "several options match")
}

func TestCheckStemLiterals(t *testing.T) {
	d := loadTestBatch(t)
	q := d.Questions[0]
	q.Text.Verify.Checks = append(q.Text.Verify.Checks, examdata.Check{Call: "{push(7), pop()}", Stem: true})
	r := CheckQuestion(&q)
	assert.Contains(t, r.Errors, "stem example {push(7), pop()}: 7 does not appear in the stem")
}

func TestCheckReferenceMustMatchExpect(t *testing.T) {
	d := loadTestBatch(t)
	q := d.Questions[0]
	q.Text.Verify.Checks[2].Expect = "5"
	r := CheckQuestion(&q)
	assert.Contains(t, r.Errors, "reference: pop() returned -1, check expects 5")
}

func TestCheckStaticRules(t *testing.T) {
	d := loadTestBatch(t)
	q := d.Questions[0]
	q.Text.Options = q.Text.Options[:3]
	q.Text.Difficulty = 2
	q.Tags = []string{"stack"}
	r := CheckQuestion(&q)
	assert.Contains(t, r.Errors, "3 options, expected 4 to 10")
	assert.Contains(t, r.Errors, "difficulty 2, the rules give 1")
	assert.Contains(t, r.Errors, "needs exactly one of arith-none, arith-light, arith-heavy, has []")

	q = d.Questions[2]
	q.Explanation = &examdata.Explanation{Topic: "Recursion", Explanation: "x"}
	r = CheckQuestion(&q)
	assert.Contains(t, r.Errors, `arith-light question: the explanation needs a "### Without calculating" section`)
}

func TestDifficulty(t *testing.T) {
	assert.Equal(t, 1, Difficulty("Math & Numbers", []string{ParityCheck, ArithLight}))
	assert.Equal(t, 3, Difficulty("Math & Numbers", []string{ArithNone}))
	assert.Equal(t, 3, Difficulty("Stack", []string{ArithHeavy}))
	assert.Equal(t, 1, Difficulty("Linked List", []string{ArithNone}))
	assert.Equal(t, 2, Difficulty("Sorting", []string{ArithNone}))
}

func TestRandomCalls(t *testing.T) {
	calls, err := randomCalls(&examdata.Random{Call: `f(randarray(randint(2, 2), 5, 5), randstring(3, "x"))`, Cases: 2, Seed: 1})
	require.NoError(t, err)
	assert.Equal(t, []string{`f({5, 5}, "xxx")`, `f({5, 5}, "xxx")`}, calls)
	_, err = randomCalls(&examdata.Random{Call: "f(randint(n, 2))", Cases: 1})
	assert.Error(t, err)
}

func TestSameText(t *testing.T) {
	assert.True(t, sameText("0.30000000000000004", "0.3"))
	assert.True(t, sameText("{1, 2.0}", "{1, 2.0}"))
	assert.False(t, sameText("{1, 2}", "{1, 3}"))
	assert.False(t, sameText("a 1", "b 1"))
}

func TestCheckLineLimit(t *testing.T) {
	d := loadTestBatch(t)
	r := CheckQuestion(&d.Questions[3])
	require.True(t, r.OK(), r.Describe())
	assert.Equal(t, `isPalindrome("ABBA") runs "while (" 4 times, the minimum is 3`, r.Options[2].Reason)

	q := d.Questions[3]
	q.Text.Verify.LineLimit = []examdata.LineLimit{{Call: `isPalindrome("ABBA")`, Pattern: "while ("}}
	q.Text.Verify.Reference = q.Text.Program()
	q.Text.Verify.Reference, _, _ = Fill(q.Text.Verify.Reference, map[string]string{"A": "i < (len ÷ 2) + 1"})
	r = CheckQuestion(&q)
	assert.True(t, r.OK(), "without max, the reference's count is the limit: "+r.Describe())
}

func TestCheckPrelude(t *testing.T) {
	q := examdata.Question{ID: 1, SimpleAnswer: "a", Tags: []string{"linked-list", "arith-none"},
		Explanation: &examdata.Explanation{Topic: "Linked List", Explanation: "x"},
		Text: &examdata.Text{Kind: "code", Type: "fill-program", Difficulty: 1,
			Instruction: "From the answer group below, select the correct answer to be inserted into ⟦A⟧ in the program. Here, the array index starts at 1.",
			Blocks:      []examdata.Block{{ClassTable: &examdata.ClassTable{Class: "Node"}}, {Program: "○integer: second(Node: n)\n  return ⟦A⟧"}},
			Blanks:      []string{"A"},
			Options: []examdata.Option{{Label: "a", Fill: map[string]string{"A": "n.next.val"}}, {Label: "b", Fill: map[string]string{"A": "n.val"}},
				{Label: "c", Fill: map[string]string{"A": "n.next.next.val"}}, {Label: "d", Fill: map[string]string{"A": "n.next"}}},
			Verify: &examdata.Verify{
				Prelude:   "class Node\n  integer: val\n  Node: next\nendclass",
				Reference: "○integer: second(Node: n)\n  Node: m ← n.next\n  return m.val",
				Checks:    []examdata.Check{{Call: "second(Node(1, Node(2, Node(3))))", Expect: "2"}},
			}}}
	r := CheckQuestion(&q)
	assert.True(t, r.OK(), r.Describe())
}

func TestPreviewOption(t *testing.T) {
	d := loadTestBatch(t)
	txt := d.Questions[0].Text
	got, err := PreviewOption(txt, "b", nil, false)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "{push(1), push(2), pop()}: returned {true, true, 2}", got[0].String())

	got, err = PreviewOption(txt, "c", nil, false)
	require.NoError(t, err)
	assert.Contains(t, got[0].String(), "error: ")

	var sb strings.Builder
	_, err = PreviewOption(txt, "b", &sb, false)
	require.NoError(t, err)
	assert.Contains(t, sb.String(), "content[index] ← i")

	_, err = PreviewOption(d.Questions[1].Text, "a", nil, false)
	assert.EqualError(t, err, "the description states no example to run")
}

func TestIndexSentence(t *testing.T) {
	q := examdata.Question{ID: 1, SimpleAnswer: "a", Tags: []string{"max", "arith-none"},
		Explanation: &examdata.Explanation{Topic: "Math & Numbers", Explanation: "x"},
		Text: &examdata.Text{Kind: "code", Type: "fill-program", Difficulty: 3,
			Instruction: "From the answer group below, select the correct answer to be inserted into ⟦A⟧ in the program.",
			Blocks:      []examdata.Block{{Program: "○integer: larger(integer: x, integer: y)\n  if (⟦A⟧)\n    return x\n  endif\n  return y"}},
			Blanks:      []string{"A"},
			Options: []examdata.Option{{Label: "a", Fill: map[string]string{"A": "x > y"}}, {Label: "b", Fill: map[string]string{"A": "x < y"}},
				{Label: "c", Fill: map[string]string{"A": "x = y"}}, {Label: "d", Fill: map[string]string{"A": "x ≠ y"}}},
			Verify: &examdata.Verify{
				Reference: "○integer: larger(integer: x, integer: y)\n  return max(x, y)",
				Checks:    []examdata.Check{{Call: "larger(3, 5)", Expect: "5"}, {Call: "larger(7, 2)", Expect: "7"}},
			}}}
	r := CheckQuestion(&q)
	assert.True(t, r.OK(), r.Describe())
	assert.Empty(t, r.Warnings)

	q.Text.Instruction += " Here, the array index starts at 1."
	r = CheckQuestion(&q)
	assert.True(t, r.OK(), r.Describe())
	assert.Len(t, r.Warnings, 1)

	q.Text.Instruction = strings.TrimSuffix(q.Text.Instruction, " Here, the array index starts at 1.")
	q.Text.Blocks[0].Program = "○integer: larger(integer: x, integer: y)\n  integer []: a ← {x, y}\n  if (⟦A⟧)\n    return a[1]\n  endif\n  return a[2]"
	r = CheckQuestion(&q)
	assert.Contains(t, r.Errors, "the question uses arrays: instruction must say the array index starts at 1")
}

func TestMathKnowledge(t *testing.T) {
	q := examdata.Question{ID: 2, SimpleAnswer: "a", Tags: []string{"triangle", "math-knowledge", "arith-none"},
		Explanation: &examdata.Explanation{Topic: "Array Manipulation", Explanation: "a + b > c"},
		Text:        &examdata.Text{Kind: "code", Type: "fill-program", Difficulty: 3}}
	var r Report
	checkStatic(&q, &r)
	assert.Contains(t, r.Errors, "Q1–Q3 test basics: no math-knowledge question here")
	assert.Contains(t, r.Errors, `math-knowledge question: the explanation must start with a "### Without the math" section`)

	q.ID = 4
	q.Explanation.Explanation = "### Without the math\n\nRun the example."
	r = Report{}
	checkStatic(&q, &r)
	for _, e := range r.Errors {
		assert.NotContains(t, e, "math")
	}
	assert.Equal(t, 3, Difficulty("Array Manipulation", q.Tags))
}
