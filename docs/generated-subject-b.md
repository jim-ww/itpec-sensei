# Generated Subject B question banks

## Goal

Effectively unlimited Subject B practice in the style of the real exam,
with the same stats as real questions. Questions are generated in advance
by an AI in batches, checked by machine, imported, and then practised like a
real exam. Nothing is generated during practice.

Research behind every number below:
[subject-b-research.md](subject-b-research.md).

## Facts from the research

- New-format Subject B exams in the bank: 2024A, 2024B, 2025A, 2025B, 2026A
  (`_FE-B`, 20 questions, 100 min). Everything up to 2023B `_FE-PM` is the
  old format (8 long questions, 150 min, sub-questions) and is excluded from
  generation input, exemplars and style rules.
- Every exam: Q1–Q16 code, Q17–Q20 security.
- Code topics use the PM taxonomy already in sensei (`Math & Numbers`,
  `Array Manipulation`, `String Processing`, `Stack`, `Linked List`,
  `Math & Data Science`, `Sorting`, `Binary Search Tree`, `Graph Traversal`,
  `Recursion`, `Queue`, `OOP & Inheritance`); security uses
  `Security Scenarios`; tags come from `pdfparse/tags.json`.
- Code question types: 66/80 fill blanks in the program, 13/80 value derived
  by running (output order, return values, count of outputs), 1/80
  computation without a program.
- 1–3 blanks (22/43/15), 4–10 options, multi-blank options are a
  Cartesian-product table.
- Security: company/person scenario, 2 blanks in the description, 6 or 9
  options, tables in 6/20, diagrams in 3/20.

## Batches

### Naming

`GEN-0001_FE-B`, `GEN-0002_FE-B`, … Zero-padded so lexical order is
generation order. `ExamPart` already maps the `-B` suffix to `pm`; a new
`core.IsGenerated(examID)` checks the `GEN-` prefix. Question IDs stay
`<examId>#<n>`, so attempts, SRS and history work unchanged.

### Composition

20 slots like a real exam: Q1–Q16 code, Q17–Q20 security, 100 minutes.
Phase 1 batches contain only Q1–Q16 (time limit 80 min); phase 2 adds
Q17–Q20 to the same batches, so IDs never change (see open question 2).

Slot plan for Q1–Q16 (derived from the 5 real exams):

| Slots | Topic | Content |
|---|---|---|
| 1–3 | Array Manipulation / Math & Numbers | conditions, simple loops, short trace |
| 4–6 | Math & Numbers | digits, mod/÷, conversions, primes, formula with pow/sqrt, bitwise |
| 7 | Recursion (or String Processing / BST) | recursive function or call order |
| 8 | Stack / Queue | array implementation or class API |
| 9 | Graph Traversal / Binary Search Tree | DFS/BFS, tree recursion |
| 10 | Linked List | singly/doubly/circular with class table |
| 11 | Sorting | selection, insertion, bubble, counting |
| 12–13 | String Processing / Array Manipulation | char-array algorithms, search, hashing |
| 14–16 | Math & Data Science / Math & Numbers / String Processing | formula from the stem: statistics, similarity, series, Markov, text mining, encoding |

Per batch of 16: 12–13 fill-program, 3–4 value-by-running (at most one
mixed or no-program); about 4 one-blank, 9 two-blank, 3 three-blank; option
counts drawn from 4/6/8/9 with an occasional 5/7/10; one class given as a
member table, one class given only as a method table; correct letter spread
over all positions.

Security slots (phase 2): one authentication/passwords, one cryptography/keys,
one web attack or secrets handling, one incident response or access
control; at least one with a table and one with a diagram rendered as text.

### Storage

One JSON file per batch in `<dataDir>/generated/`. Not inside
`<dataDir>/questions/`, because `itpec-sensei data` deletes and replaces
that directory. `LoadBank` reads both directories. Progress stays in SQLite
as today; batch content is files so it can be read, diffed and shared.

### File format

The batch file is the existing `examdata.ExamData` shape plus new optional
fields, so the bank loader, topics, tags and stats keep working. A question
without `image` is a text question.

```json
{
  "examId": "GEN-0001_FE-B",
  "examInfo": {"exam": "Fundamental IT Engineer Examination (Subject B, generated)",
               "totalQuestions": 16, "durationMinutes": 80},
  "generated": {"format": 1, "createdAt": "2026-12-01", "generator": "<model>",
                "briefVersion": 1, "phase": "code"},
  "questions": [{
    "id": 4,
    "answer": "b",
    "explanation": {"topic": "Math & Numbers", "explanation": "markdown"},
    "tags": ["digit-manipulation", "modulo-arithmetic"],
    "text": {
      "kind": "code",
      "type": "fill-program",
      "difficulty": 1,
      "arrayBase": 1,
      "instruction": "From the answer group below, select the correct combination of answers to be inserted into ⟦A⟧ and ⟦B⟧ in the program.",
      "blocks": [
        {"para": "The function sumDigits receives a non-negative integer value num as argument, and returns the sum of the digits of num."},
        {"program": "○integer: sumDigits(integer: num)\n  integer: sum ← 0\n  while (num > 0)\n    sum ← ⟦A⟧\n    num ← ⟦B⟧\n  endwhile\n  return sum"}
      ],
      "blanks": ["A", "B"],
      "options": [
        {"label": "a", "fill": {"A": "sum + num mod 10", "B": "num mod 10"}},
        {"label": "b", "fill": {"A": "sum + num mod 10", "B": "integer part of (num ÷ 10)"}}
      ],
      "verify": {
        "checks": [
          {"call": "sumDigits(0)", "expect": "0"},
          {"call": "sumDigits(4096)", "expect": "19", "stem": false}
        ],
        "reference": "○integer: sumDigits(integer: num)\n  …independent solution…",
        "random": {"call": "sumDigits(randint(0, 99999))", "cases": 200, "seed": 1}
      },
      "status": "verified"
    }
  }]
}
```

Fields of `text`:

| Field | Meaning |
|---|---|
| `kind` | `code` or `security` |
| `type` | `fill-program`, `trace` (blanks in the description, values come from running), `mixed`, `compute` (no visible program; hidden reference computes the answer), `security` |
| `difficulty` | 1–3, set by the generator, later compared with real accuracy |
| `arrayBase` | 1 or 0 (real exams use 0 in 3/80) |
| `instruction` | the "From the answer group below …" line |
| `blocks` | ordered content: `para`, `list`, `table` (caption, header, rows; cells may hold blanks), `classTable` (members / constructors / methods), `functions` (built-in table), `box` (framed text), `formula`, `program`, `figure` (text form, see phase 2) |
| `blanks` | blank names in order of first appearance; a blank may occur several times |
| `options` | label + one fill per blank; a fill may be several lines (statement block) |
| `verify` | see below; absent for security questions without a computable part |
| `status` | `verified`, `unverified`, `reviewed`, `disputed` |

Blank placeholder: `⟦A⟧`. It never collides with array literals `{}` or
indexing `[]`. A line that contains only a placeholder is a statement blank:
its fill is inserted with that line's indentation on every line. With one
blank the renderer shows an empty box, as the real exam does.

## Verifying code questions

The checker (`itpec-sensei gen check`) runs every question through the
`pseudo` interpreter. The `answer` letter written by the AI is only
compared with the result; it is never trusted on its own.

Where expected results come from:

1. Examples stated in the stem (`checks` with `"stem": true`): literal
   values the user also reads. The checker asserts each literal appears in
   the stem text.
2. A hidden `reference` program that exposes the same entry points and is
   written independently of the blanked program (different algorithm where
   possible, e.g. brute force). The reference must satisfy every stem
   example; its results on all other checks and random cases become the
   expected values.
3. For `trace` questions the program is complete; the description blanks'
   values are computed by running `verify.derive` calls (output lines,
   return value, global, with a formatting rule such as "join lines with
   ', '" or "round to 1 decimal"). For `compute` questions the hidden
   reference computes them.

Procedure per question:

1. Parse the reference, run all checks; every stem expectation must hold.
2. For each option: substitute the fills, parse, `Run`, evaluate every check
   and `random.cases` generated inputs (`randint`, `randarray`, `randstring`
   evaluated by the checker, fixed seed), compare output and return value
   (and globals listed in `compare`) with the reference. A parse error,
   runtime error (including out-of-range access), step limit or depth limit
   counts as not matching.
3. Optional `lineLimit` checks count how often a line runs (via the tracer),
   for stems that require "the minimum number of iterations".
4. Accept only if exactly one option matches everything and its label equals
   `answer`. For `trace`/`compute`, exactly one option's values must equal
   the derived values.
5. Write a per-option report: which check rejected each distractor and with
   what result. It is shown after answering ("b) sumDigits(4096) returned 4,
   expected 19") and kept in the file.

Additional static rules: 1–3 blanks, 4–10 options, distinct option rows, one
answer letter, no sub-questions, no per-blank answer groups (these are the
old-format shapes, so the schema cannot express them and the checker
rejects anything resembling them), notation must parse with the current
interpreter, program ≤ 50 lines, no `random_int` until the interpreter has a
seeded version.

Remaining risk, stated once: if the stem, its examples and the reference are
all wrong in the same way, the checker passes the question. The user can
report a question during practice (`x`), which sets it to `disputed` and
removes it from stats.

## Validating security questions

The interpreter cannot check them. Each has `status: "unverified"` after
generation and is shown with a `[unverified]` marker until reviewed.

- `gen review <batch>` prints a blind-review prompt per question: the
  question without the answer. A second AI session (preferably a different
  model) answers it, explains why each other option is wrong, and lists any
  second defensible option or missing clue.
- The verdict is imported (`gen review --import`): same letter and no
  defensible alternative → `reviewed`; otherwise `disputed`, and the
  question is regenerated.
- Parts that are computable (password entropy, log classification counts,
  access matrix permutations) carry a hidden reference program and are
  verified like `compute` code questions.
- Each option needs a `rationale` (why right or wrong) in the file; the
  reviewer checks the rationales against the stem's clues.

## Generation pipeline

```
gen prompt ──► AI writes GEN-0004_FE-B.json ──► gen check ──► fix failures ──► gen import
                                                   ▲                │
                                                   └────────────────┘
```

- `itpec-sensei gen prompt [--phase code|security] [--batch GEN-0004_FE-B]`
  prints one prompt: the style brief (instruction templates, stem phrases,
  class-table format, distractor patterns and difficulty sources from the
  research), the slot plan for that batch with topics and types assigned,
  the JSON schema, the supported pseudocode subset (generated from what the
  interpreter parses), 3–4 real exemplars rewritten in the schema (from
  `pseudo/testdata`, FE-B only), and an avoid-list for dedup.
- A Claude Code skill `.claude/skills/generate-subject-b/SKILL.md` runs the
  loop: get the prompt, write the file, run `gen check`, regenerate only the
  failing questions, repeat until all pass, then `gen import`.
- `gen import` re-runs the checker and copies the file to
  `<dataDir>/generated/`. `gen list` shows batches, status counts and
  calibration flags.
- Explicit rule in the brief and in the checker: only the new Subject B
  format; never old FE-PM style (case study, sub-questions, several answer
  groups).

### Dedup

- Normalised program fingerprint: tokens from the `pseudo` lexer with
  identifiers renamed by first appearance and whitespace removed; token
  4-gram Jaccard similarity ≥ 0.6 against any imported generated question
  or transcribed real program rejects the question.
- Same algorithm is allowed across batches (real exams repeat palindrome,
  Hamming distance and the same graph), but not twice in one batch, and not
  in the same slot in consecutive batches.
- Real questions without a transcription are covered by the avoid-list
  (topic, tags, function name, one-line summary from `explanation`); the
  generator must not reuse their exact scenario and numbers.
- Stem similarity (word 3-gram Jaccard ≥ 0.7) is reported as a warning.

## Practice UX

- `practice --source generated`, `practice --exam GEN-0002_FE-B`; all other
  flags as today. A full-exam simulation is
  `--exam GEN-… --order sequential --time-limit 80m`.
- Text questions render in the terminal: instruction, stem blocks, tables
  with box-drawing lines, `[Program]`, the program, `Answer group` as a
  list or a grid table. Blanks show as reverse-video `[ A ]`.
- Syntax highlighting of the program and code-like option cells, using the
  `pseudo` lexer. Default on; default off when the session is a timed
  full-exam simulation (the real exam has none). `--highlight=true|false`
  overrides; `h` at the prompt toggles.
- Before submitting:
  - `c?` shows the program with option c filled in, inserted text marked.
  - `c!` runs the stem's example calls with option c and shows output,
    return value or error.
  - `c!!` shows the line trace (`pseudo` tracer) for the first example.
  - `c` submits.
- `c!` and `c!!` usually reveal which option matches the stated example. They
  are disabled in timed full-exam simulation, and an attempt that used them
  is stored with `assisted = true`.
- After submitting: correctness, the explanation, and the verification report
  for the other options.
- `x` reports a broken question (status `disputed`, excluded from stats and
  selection).
- Writing your own code: out of scope (future).

## Stats and history

- `ScopeFilter` and `QuestionFilter` get `Source` (`real`, `generated`, or
  empty for both). Existing summary sections show real questions only, so
  real PM numbers stay comparable over time.
- New summary section "Generated Subject B" with the same views as AM/PM:
  answered, accuracy (assisted attempts listed separately), per-topic bars,
  per-batch coverage bars, timing.
- Comparison table per topic: real FE-B accuracy (n) vs generated accuracy
  (n), difference.
- Batch calibration: expected accuracy of a batch = sum over its answered
  questions of your real FE-B accuracy in that question's topic. A batch
  with ≥ 10 answered questions is flagged "too easy" when actual − expected
  > +20 pp, "too hard" when < −20 pp. Shown in the summary and `gen list`;
  feeds back into `gen prompt` (difficulty hint for the next batch).
- `history`, `sessions`, `topics`, `tags`, `reset` accept `--source`;
  `reset exam:GEN-0003_FE-B` works as today.
- Schema changes: `attempts.assisted BOOLEAN NOT NULL DEFAULT FALSE`;
  table `question_reports(question_id, reason, created_at)`.

## MCP

| Tool | Change |
|---|---|
| `get_next_question`, `get_question` | new input `source`; for text questions return `format: "text"`, `text` (rendered plain text, program in a code block), `blanks`, `options`, `status`; no image. Tool description: relay `text` verbatim. |
| `preview_option` (new) | `{questionId, option, run}` → program with the option filled; with `run`, output of the stem examples. Marks the session's next answer to that question as assisted. |
| `submit_answer` | unchanged input; result adds `optionReport` for generated questions and records `assisted`. |
| `report_question` (new) | `{questionId, reason}` → `disputed`. |
| `get_progress_summary`, `get_history`, `get_sessions`, `get_exam` | `source` filter; summary gets a `generated` block with the per-topic comparison and batch flags. |
| `list_topics` | adds `generatedExams` with status counts. |

Generation through MCP (`generation_brief`, `import_generated_batch`) is
possible later with the same core functions; the CLI and skill come first.

## Interpreter work needed

The checker can only accept notation the interpreter parses, so the
generator is limited to the supported subset until these exist (all seen
in real FE-B questions):

1. Built-ins `pow`, `sqrt`, `abs`, `floor`, `log`, `max`, `min` and the
   phrases `square root of`, `absolute value of`, `raised to the power of`.
2. `swap a and b` / `swap the values of a and b`.
3. Labelled loops (`// α`, `exit the for block marked α`), `while (true)`.
4. Array base 0 per program.
5. `{n zeros}`, `{N undefined}`, `prepend x to s`, `x exists in a`.
6. Bitwise operators `& | ^ << >>`, 8-bit type, binary literals.
7. Class inheritance with super constructor and overriding.
8. Seeded `random_int`.
9. Exported token stream for highlighting and dedup.

## Implementation steps

Phase 1 (code questions):

1. `examdata`: text question types (`Text`, blocks, options, verify, status) and batch `generated` metadata.
2. `core`: load `<dataDir>/generated/*.json`, `IsGenerated`, image lookup skipped for text questions.
3. `pseudo`: built-in math functions and phrases.
4. `pseudo`: `swap` statement.
5. `pseudo`: labelled loops and `while (true)`.
6. `pseudo`: array base option.
7. `pseudo`: `{n zeros}`, `{N undefined}`, `prepend`, `exists in`.
8. `pseudo`: exported token stream.
9. New package `subjectb`: blank substitution with statement-block indentation, tests using real questions from `pseudo/testdata` rewritten in the schema.
10. `subjectb`: checker (reference, stem checks, random cases, uniqueness, per-option report).
11. `subjectb`: `lineLimit` checks via the tracer.
12. `gen check` command.
13. `subjectb`: dedup fingerprints; wire into `gen check`.
14. `gen import` and `gen list`.
15. `gen prompt` (brief, slot plan, exemplars, avoid-list).
16. Claude Code skill `generate-subject-b`.
17. First batch `GEN-0001_FE-B` (content commit).
18. `termui`: text question renderer (blocks, tables, answer grid).
19. `termui`: pseudocode highlighter; `--highlight` flag and `h` toggle.
20. Practice loop: text questions, `c?` fill preview.
21. Migration `attempts.assisted`; `c!` run and `c!!` trace preview.
22. `x` report, `question_reports` table, exclusion from selection and stats.
23. `Source` in `ScopeFilter`/`QuestionFilter`; real-only default in existing summary sections.
24. Summary "Generated Subject B" section, topic comparison, batch calibration flags.
25. `--source` for history, sessions, topics, tags, reset.
26. MCP: text payload and `source` in `get_next_question`/`get_question`.
27. MCP: `preview_option`, `report_question`, `optionReport`, generated block in summary.
28. `pseudo`: bitwise operators and 8-bit type.
29. `pseudo`: class inheritance.
30. `pseudo`: seeded `random_int`; allow it in the checker.

Phase 2 (security, after phase 1 is complete):

31. Security blocks: `box`, tables with blanks in cells, `sequence` (numbered messages), `topology` (zones, nodes, links), `diagram` (components and arrows); renderer for each.
32. Security schema rules in `gen check` (rationale per option, 2–3 blanks, 6/9-option grids).
33. `gen review` blind-review prompt and `--import` of verdicts; status handling.
34. Hidden reference programs for computable security parts.
35. `gen prompt --phase security`; fill Q17–Q20 of existing batches; duration becomes 100 min.
36. MCP: security text payload with status marker.

## Open questions

1. Batch ID `GEN-0001_FE-B` acceptable, or a date-based form such as `2026G1_FE-B`?
2. Phase 1 batches have 16 questions (80 min) and get Q17–Q20 later under the same ID. Or should phase 2 start fresh 20-question batches?
3. Keep batches local in `<dataDir>/generated/`, or also commit them to the repo / ship them in releases?
4. Existing summary sections real-only by default (proposed), or combined with generated?
5. Should assisted attempts (`c!`, `c!!`) count in accuracy and in the SRS review queue, or be shown separately only (proposed)?
6. Should generated questions mix with real ones in `review` and `weak` modes, or only when `--source generated` is given?
7. Which model generates and which reviews? Same model for both, or a different one for review?
8. Implement missing notation (0-based arrays, bitwise, inheritance, random) before the first batch, or start with the supported subset and add them later (proposed order above)?
9. Explanations written by the generating AI plus the automatic per-option report — enough, or should explanations also go through review?
