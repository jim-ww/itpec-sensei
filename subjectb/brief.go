package subjectb

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/jim-ww/itpec-sensei/pseudo"
)

// BriefVersion is written into generated batches; bump it when the brief
// changes in a way that matters for comparing batches.
const BriefVersion = 1

// exemplars are real FE-B questions rewritten in the batch schema.
//
//go:embed testdata/GEN-9999_FE-B.json
var exemplars string

// BriefInput is what Brief needs besides the fixed style rules.
type BriefInput struct {
	ExamID    string
	CreatedAt string
	Slots     []Slot
	Avoid     []string // one line per question not to repeat
	Hint      string   // calibration feedback from earlier batches, may be empty
	Path      string   // where the generator writes the file
}

// Brief returns the generation prompt for one batch of code questions.
func Brief(in BriefInput) string {
	var plan strings.Builder
	for _, s := range in.Slots {
		plan.WriteString("- " + s.String() + "\n")
	}
	avoid := "(none yet)"
	if len(in.Avoid) > 0 {
		avoid = "- " + strings.Join(in.Avoid, "\n- ")
	}
	hint := ""
	if in.Hint != "" {
		hint = "\n## Calibration from earlier batches\n\n" + in.Hint + "\n"
	}
	return strings.NewReplacer(
		"{{examId}}", in.ExamID,
		"{{createdAt}}", in.CreatedAt,
		"{{path}}", in.Path,
		"{{briefVersion}}", fmt.Sprint(BriefVersion),
		"{{plan}}", plan.String(),
		"{{avoid}}", avoid,
		"{{hint}}", hint,
		"{{notation}}", pseudo.Notation(),
		"{{exemplars}}", strings.TrimSpace(exemplars),
	).Replace(briefTemplate)
}

const briefTemplate = `# Write generated FE Subject B code questions: batch {{examId}}

You write practice questions for the ITPEC Fundamental IT Engineer exam,
Subject B (new format, 2024 onward), questions Q1–Q16 (algorithms and
programming). Write them to {{path}} as one JSON file in the schema below.
A machine checker runs every option through a pseudocode interpreter; a
question is accepted only if exactly one option behaves like your hidden
reference solution and it is the option the answer names.

## Format rules (never break these)

- Only the new Subject B format: one question, one answer group, one
  answer letter. Never the old FE-PM format (case studies, Subquestion 1/2,
  one answer group per blank, 8 long questions). The checker rejects
  anything resembling it.
- 1 to 3 blanks, named A, B, C, written ⟦A⟧ ⟦B⟧ ⟦C⟧ where they appear.
  The same blank may appear several times ("The same answer goes into both
  blanks"). A line holding only ⟦A⟧ is a statement blank; its fill may be
  several lines (a 2-line block whose order matters is a good hard blank).
- 4 to 10 options labelled a, b, c, … in order. Multi-blank options are a
  Cartesian product of per-blank candidates in a fixed order (2×2=4,
  3×2=6, 2×2×2=8, 3×3=9, 5×2=10), first blank varying slowest; a
  hand-picked subset is allowed. Every row distinct.
- The correct option must be the letter given in the slot plan.
- Programs ≤ 50 lines, typically 10–25. Inputs small: arrays of 4–11
  elements, strings ≤ 10 characters, integers < 100000, traces ≤ ~15 steps.
- Only notation the interpreter accepts (section Notation below). Classes
  are given to the reader as tables (classTable block), never as code;
  declare them with class … endclass in "verify.prelude", which the
  checker puts before the program and before the reference but the reader
  never sees. The same goes for library classes described only by a
  method table (Stack, Queue, PrioQueue).

## Question types

- fill-program: blanks in the program. Instruction:
  "From the answer group below, select the correct answer to be inserted into ⟦A⟧ in the program." (one blank; the renderer shows an empty box)
  "From the answer group below, select the correct combination of answers to be inserted into ⟦A⟧ and ⟦B⟧ in the program."
  "… into ⟦A⟧ through ⟦C⟧ in the program."
- trace: the program is complete; blanks are in the description and their
  values come from running it: output order, return values of given calls,
  the number of times a string is output, final array contents. Instruction
  "… to be inserted into ⟦A⟧ in the description." Options list values,
  sequences ("J", "M", "F") or tuples ((14, 6)).
- mixed: one blank in the description, one in the program: "… into ⟦A⟧ in
  the description and ⟦B⟧ in the program."
- compute: no visible program; the hidden reference computes the values.
When the question uses arrays, end the instruction with "Here, the array index starts at 1." (or "starts at 0." with
"arrayBase": 0 — rarely, at most one per batch). Without arrays, leave the
sentence out; a question that indexes characters of a string says in the
stem where positions start ("The positions of the characters in a string
start at 1."). Every built-in function table is introduced by a sentence
in the stem, and its parameter types match how the program calls it.

## Stem style (English, verbatim templates from real exams)

- "The function X receives … as an argument and returns …" / "The procedure X … outputs …"
- "For example, when the function X is called as X(…), the return value is 5."
- "When the procedure is called as traverse(1), the output is in the order ⟦A⟧."
- "Note that division is performed for data type integer, that is, a ÷ b is the quotient of a divided by b." or "In the program, division is performed in data type real." (then "realDivision": true)
- "In the program, areas outside of the array must not be referenced."
- "The procedure should use the minimum number of iterations for any number of characters in the string." (enforce with lineLimit)
- "Here, pow(x, y) function returns a real value by raising x to the power of y."
- "The table shows the description of the class Node. The Node-type variable holds a reference to an instance of the class Node."
Layout: stem paragraphs → optional table with caption (Table …) → the
program block → options. Built-in functions the program uses get a
functions block (Function | Return value | Description). Bitwise operators
get a table (Operator | Name).

## What makes good distractors (most frequent first)

1. Off-by-one in bounds and indexes (i / i + 1, n - 1 / n, j / j - 1).
2. Comparison variants (< ≤ > ≥ =, = vs ≠, is undefined vs is not undefined).
3. and vs or.
4. Swapped operands or arguments (pow(x, 1 ÷ n) vs pow(1 ÷ n, x), P[1,2] vs P[2,1]).
5. Values swapped between blanks.
6. Wrong variable (a consumed variable instead of the original, head.next vs head.next.next).
7. Order of two statements in a block.
8. ÷ vs mod, integer part of (x ÷ 10) vs x mod 10.
9. Increment direction.
10. Wrong operator family (& vs |, << vs >>, + vs ×).
11. For trace questions: the result of a common misconception (LIFO instead
    of FIFO, DFS order for BFS, ignoring a statement, elseif read as a
    separate if).
Every distractor must fail at least one check: a different return value or
output, a runtime error (out-of-range access, undefined arithmetic), an
endless loop, or more iterations than the minimum. Make the stem's own
example pass for some distractors where natural, so the reader must think
beyond the example; your other checks and random cases then reject them.

## Difficulty, arithmetic load, and explanations

Tag every question with exactly one arithmetic-load tag:
- arith-none: answerable from structure alone (which blank completes the formula, loop or condition)
- arith-light: a few one-digit steps or comparisons
- arith-heavy: tracing values through several steps, multi-digit arithmetic, real numbers
A trace or compute question with numeric answers is never arith-none.

"difficulty" follows from type, first match wins: 1 if tagged
parity-check (the condition is a mod … = 0 check); 3 for any math (tag
math-knowledge, topic
Math & Numbers or Math & Data Science, or tagged arith-light/arith-heavy);
1 for Stack, Queue, Linked List; 2 otherwise. The checker recomputes it.

Separately from arithmetic load, tag math-knowledge when answering needs
math or domain knowledge the stem does not spell out (triangle
inequality, Pythagoras, acute/obtuse, prime properties, series, Markov
chains, statistics formulas). Q1–Q3 never need it: they test basics
(conditions, loops, arrays), and any rule they use is stated in the stem.
A math-knowledge question is difficulty 3, and its explanation starts
with a section "### Without the math": how to eliminate options without
knowing the math, above all by running the stem's example call through
each option (e.g. "triangleKind(3, 4, 5) must return \"right\"; with A =
a + b ≥ c it returns \"none\", so e and f are out"). Every math-knowledge
question states at least one example call in the stem for this.

The first tag names the algorithm (palindrome, counting-sort, gcd,
cosine-similarity, …), lowercase with hyphens; then 1–3 concept tags
(modulo-arithmetic, digit-manipulation, recursion, linked-list,
bitwise-operations, …); then the arithmetic tag; then skip-candidate,
math-knowledge or parity-check if they apply. One algorithm at most once per batch.

The explanation (markdown) says why the answer is right and, briefly, why
each kind of distractor is wrong. For every arith-light and arith-heavy
question it has a section starting with the line
"### Without calculating": how to rule out options from the code alone —
unused or consumed variables, loop bounds and direction, which variable
accumulates, types (an integer variable can't take a real expression),
the structure of the stem's formula, off-by-one patterns, options that
break a stated constraint. If no option can be ruled out that way, say so
in that section and add the tag skip-candidate (the reader practises
recognising questions to skip fast). Explanations must not rely on mental
arithmetic beyond one-digit steps.

## The verify object (hidden from the reader)

- "reference": an independent solution exposing the same functions
  (different algorithm where possible, e.g. brute force). Required whenever
  there are checks. Never copy the blanked program into it.
- "checks": calls evaluated on the reference and every option, each on a
  fresh interpreter after the program's top level ran. "call" is an
  expression; "{f(1), f(2)}" evaluates several calls in order (useful for
  push/pop sequences); "" only runs the top level (scripts). "expect" is
  the reference's return value as the interpreter formats it (strings
  quoted, reals with a decimal point, arrays {1, 2}); "output" the printed
  lines joined by newlines. Mark the stem's own examples "stem": true; every
  number and string literal of such a check must appear in the stem text.
- "random": {"call": "f(randarray(randint(3, 8), 0, 99))", "cases": 100,
  "seed": 1}: randint(lo, hi), randarray(n, lo, hi), randstring(n,
  "alphabet") are replaced by literals. Use it for every fill-program
  question where inputs can be random.
- "prelude": hidden code (class declarations) run before the program and
  the reference.
- "compare": names of globals to compare after each check.
- "lineLimit": [{"call": …, "pattern": "while (", "max": 3}] — lines
  containing pattern may run at most max times (0 = as often as in the
  reference); for "minimum number of iterations" stems.
- "derive" (trace, mixed, compute): [{"blank": "A", "call": "f(5)", "take":
  "output" | "return" | "count", "join": ", ", "match": "call", "round":
  1}] computes a description blank's value; the correct option's fill must
  equal it (spacing and quotes ignored), and no other option's may.
Run the checks in your head before writing them; the checker will tell
you anyway.

## Slot plan for {{examId}}

{{plan}}
Spread inside the batch: one class given as a member-variable table (the
linked list slot), one class given only as a method table (the stack/queue
or graph slot).
{{hint}}
## Do not repeat these questions (real exams and earlier batches)

Same algorithm in a different scenario is fine across batches; the exact
scenario, function name and numbers are not. Programs more than 60%
similar (token 4-grams, names ignored) to any of them are rejected.

{{avoid}}

## Batch file

{"examId": "{{examId}}",
 "examInfo": {"exam": "Fundamental IT Engineer Examination (Subject B, generated)", "totalQuestions": 16, "durationMinutes": 80},
 "generated": {"format": 1, "createdAt": "{{createdAt}}", "generator": "claude-opus", "briefVersion": {{briefVersion}}, "phase": "code"},
 "questions": [ … ]}

Each question: {"id": n, "answer": "b", "explanation": {"topic": "<slot
topic>", "explanation": "markdown"}, "tags": [...], "text": {"kind":
"code", "type": …, "difficulty": …, "arrayBase": 1, "realDivision": false,
"instruction": …, "blocks": [...], "blanks": [...], "options": [...],
"verify": {...}, "status": "unverified"}}.

Blocks, one key each: {"para": "…"}, {"list": ["…"]}, {"table": {"caption":
"Table …", "header": [...], "rows": [[...]]}}, {"classTable": {"class":
"ListElement", "members": [["val", "integer", "…"]], "constructors":
[["ListElement(integer: v)", "…"]], "methods": [["push(integer: x)",
"None", "…"]]}}, {"functions": {"header": ["Function", "Return value",
"Description"], "rows": [...]}}, {"formula": "…"}, {"program": "…"}.
Write Unicode notation (← × ÷ ≠ ≤ ≥ ○), indent with 2 spaces.

## Exemplars: real FE-B questions in this schema

These are transcriptions of real questions; they show the shape, not the
content to write (they are on the do-not-repeat list).

{{exemplars}}

## Notation the interpreter accepts

{{notation}}
`
