# Generated Subject B question banks

## Goal

Effectively unlimited Subject B practice in the style of the real exam.
Questions are generated in advance by Claude Opus in batches, checked by
machine, imported, and then practised like a real exam. Nothing is
generated during practice. Generated questions keep their own statistics,
fully separate from real questions (see [Stats and history](#stats-and-history)).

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
`<examId>#<n>`, so attempts and history are stored unchanged; every query
filters by source (see [Stats and history](#stats-and-history)), so the
`pm` part never mixes generated with real questions.

### Composition

20 slots like a real exam: Q1–Q16 code, Q17–Q20 security, 100 minutes.
Phase 1 batches contain only the 16 code questions Q1–Q16 (time limit
80 min); phase 2 adds Q17–Q20 to the same batches, so IDs never change.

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

### Difficulty

Difficulty is tagged by question type, not derived from the user's past
answers (there are too few answers per question for that). Rules, first
match wins:

| Difficulty | Question type |
|---|---|
| 1 (easy) | parity or divisibility checks (`x mod 2 = 0`, `mod … = 0` as the whole condition); tag `parity-check` |
| 3 (hard) | any math: `math-knowledge`, arithmetic to trace (`arith-light`, `arith-heavy`), factorial, sin/cos, series, statistics, or other math terms in the stem; topics Math & Numbers and Math & Data Science |
| 1 (easy) | Stack, Queue, Linked List |
| 2 | everything else |

A batch mixes all three like a real exam; the slot plan already fixes
most of it (slots 4–6 and 14–16 are hard).

### Storage

One JSON file per batch in `<dataDir>/generated/`. Not inside
`<dataDir>/questions/`, because `itpec-sensei data` deletes and replaces
that directory. `LoadBank` reads both directories. Progress stays in SQLite
as today; batch content is files so it can be read and diffed. Batches are
local only for now: not committed to the repo and not shipped in releases.

### File format

The batch file is the existing `examdata.ExamData` shape plus new optional
fields, so the bank loader, topics, tags and stats keep working. A question
without `image` is a text question.

```json
{
  "examId": "GEN-0001_FE-B",
  "examInfo": {"exam": "Fundamental IT Engineer Examination (Subject B, generated)",
               "totalQuestions": 16, "durationMinutes": 80},
  "generated": {"format": 1, "createdAt": "2026-12-01", "generator": "claude-opus",
                "briefVersion": 1, "phase": "code"},
  "questions": [{
    "id": 4,
    "answer": "b",
    "explanation": {"topic": "Math & Numbers", "explanation": "markdown"},
    "tags": ["digit-manipulation", "modulo-arithmetic", "arith-none"],
    "text": {
      "kind": "code",
      "type": "fill-program",
      "difficulty": 3,
      "arrayBase": 1,
      "realDivision": false,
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
          {"call": "sumDigits(0)", "expect": "0", "stem": true},
          {"call": "sumDigits(4096)", "expect": "19"}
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
| `difficulty` | 1–3, from the question type (see [Difficulty](#difficulty)); the checker recomputes it from topic and tags and rejects a mismatch |
| `arrayBase` | 1 or 0 (real exams use 0 in 3/80); the checker runs the interpreter with `ZeroBased` for 0, and the instruction line says "Here, the array index starts at 0."; with 1 it says "… starts at 1." only when the question uses arrays |
| `realDivision` | the stem says "division is performed in data type real"; the checker runs the interpreter with `RealDivision` |
| `instruction` | the "From the answer group below …" line |
| `blocks` | ordered content: `para`, `list`, `table` (caption, header, rows; cells may hold blanks), `classTable` (members / constructors / methods), `functions` (built-in table), `box` (framed text), `formula`, `program`, `figure` (preformatted text), `sequence` (numbered messages `from → to: label`), `topology` (zones with their nodes, undirected links), `diagram` (components as an indented tree, connections, notes such as `* token stored here`) |
| `blanks` | blank names in order of first appearance; a blank may occur several times |
| `options` | label + one fill per blank; a fill may be several lines (statement block); security options add a `rationale` (why right or wrong), shown after answering |
| `verify` | see below; absent for security questions without a computable part |
| `status` | `verified`, `unverified`, `reviewed`, `disputed` |

Blank placeholder: `⟦A⟧`. It never collides with array literals `{}` or
indexing `[]`. A line that contains only a placeholder is a statement blank:
its fill is inserted with that line's indentation on every line. With one
blank the renderer shows an empty box, as the real exam does.

## Verifying code questions

The checker (`itpec-sensei gen check`) runs every question through the
`pseudo` interpreter. The `answer` letter written by the generator is only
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
interpreter, program ≤ 50 lines. Programs using `random_int` run every
option and the reference with the same fixed seed (`verify.random.seed`),
so their outputs are comparable.

Remaining risk, stated once: if the stem, its examples and the reference are
all wrong in the same way, the checker passes the question. The user can
report a question during practice (`x`), which sets it to `disputed` and
removes it from stats.

## Validating security questions

The interpreter cannot check them. Each has `status: "unverified"` after
generation and is shown with a `[unverified]` marker until reviewed.

Claude Opus is the only model available, so it both generates and reviews.
Independence comes from separate sessions with different prompts: the
reviewer session starts fresh and never sees the generator's reasoning,
answer letter, rationales or explanation.

- `gen review <batch>` prints a blind-review prompt per question: the
  question text and options only. The reviewer session answers it,
  explains why each other option is wrong, and lists any second defensible
  option or missing clue. Its prompt is written separately from the
  generation brief (it describes the job of an exam reviewer, not of a
  question writer).
- The verdict is imported (`gen review --import verdicts.txt <file>`):
  same letter and no defensible alternative or missing clue → `reviewed`;
  otherwise `disputed`, and the question is repaired or regenerated in a
  new generator session and reviewed again. The verdict stays in the
  question's `review` field. Security questions get their own reviewer
  instructions (`gen review --kind security`), written for a security
  exam reviewer, in a session separate from the code review.
- Parts that are computable (password entropy, log classification counts,
  access matrix permutations) carry a hidden reference program and are
  verified like `compute` code questions.
- Each option needs a `rationale` (why right or wrong) in the file. The
  rationales are for the explanation shown after answering; they stay out
  of the review prompt.

## Generation pipeline

```
gen prompt ──► Claude Opus writes GEN-0004_FE-B.json ──► gen check ──► fix failures ──► gen import
                                                   ▲                │
                                                   └────────────────┘
```

- `itpec-sensei gen prompt --phase security --batch GEN-0004_FE-B` prints
  the security brief for Q17–Q20: style from the research (Company X /
  Mr. T scenarios, blank sentence patterns, distractor kinds, 3×2/3×3
  option grids, rationale per option), a slot plan with one theme per
  question (authentication, cryptography/keys, web attack or secrets,
  incident response or access control) and the figure it carries (at
  least one table and one text diagram), the block forms for figures, and
  an avoid-list of real and generated security questions. The part file
  is joined into the batch with `gen merge`, which makes it 20 questions,
  100 minutes.
- `itpec-sensei gen prompt [--phase code|security] [--batch GEN-0004_FE-B]`
  prints one prompt: the style brief (instruction templates, stem phrases,
  class-table format, distractor patterns and difficulty sources from the
  research), the slot plan for that batch with topics and types assigned,
  the JSON schema, the supported pseudocode subset (generated from what the
  interpreter parses), 3–4 real exemplars rewritten in the schema (from
  `pseudo/testdata`, FE-B only), and an avoid-list for dedup.
- A Claude Code skill `.claude/skills/generate-subject-b/SKILL.md` runs the
  loop: get the prompt, write the file, run `gen check`, regenerate only the
  failing questions, repeat until all pass, run one blind-review pass,
  then `gen import`.
- Blind review of code questions (phase 1): `gen review <file>` prints
  each question as the user sees it (text and options, no answer,
  explanation, reference or report). A fresh Claude Opus session, which
  never sees the generator's reasoning, answers each one and names any
  second defensible option or missing clue. A different letter or a
  defensible alternative sends that question back to a generator session.
  `gen review --import verdicts.txt <file>` records the verdicts in the
  batch (`review` per question): an agreeing code question keeps its
  status, a disagreeing one becomes `disputed`.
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
  `--exam GEN-… --order sequential --time-limit 80m`. Without
  `--source generated` (or a `GEN-` exam), practice never picks generated
  questions, including in `review` and `weak` modes.
- Text questions render in the terminal: instruction, stem blocks, tables
  with box-drawing lines, `[Program]`, the program, `Answer group` as a
  list or a grid table. Blanks show as reverse-video `[ A ]`.
- Syntax highlighting of the program and code-like option cells, using the
  `pseudo` lexer. Default on; default off when the session is a timed
  full-exam simulation (the real exam has none). `--highlight=true|false`
  overrides; `hl` at the prompt toggles (not `h`, which is an option letter).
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
  for the other options; for security questions the rationale of every
  option.
- Security questions carry a marker: `[reviewed, not machine-verified]`
  once a blind reviewer confirmed them, `[unverified: not reviewed yet]`
  before. The generated summary splits accuracy into code (Q1–Q16) and
  security (Q17–Q20).
- `x` reports a broken question (status `disputed`, excluded from the
  generated stats and from selection).
- Writing your own code: out of scope (future).

## Stats and history

Generated questions share no statistics with real ones anywhere. An
attempt at a generated question never enters a real number (accuracy,
timing, coverage, topic or tag stats, SRS review queue, weak-topic
ranking), and real attempts never enter generated numbers. Concretely:
generated answers never add to the AM, PM or overall summary percentages
or to any topic view; generated questions get their own summary section,
and the topics listed there count generated attempts only. Calibration
(below) reads real stats, which is fine, since it writes nothing back.

- `ScopeFilter` and `QuestionFilter` get `Source` (`real` or
  `generated`), defaulting to `real` everywhere. Every existing view
  (summary sections, `history`, `sessions`, `topics`, `tags`, `review`,
  `weak`, MCP tools) shows real questions only unless `--source generated`
  is given; there is no combined view.
- Generated questions get their own SRS review queue and weak-topic
  ranking, used only by `practice --source generated --mode review|weak`.
- Separate summary section "Generated Subject B" with the same views as
  AM/PM: answered, accuracy, per-topic bars, per-batch coverage bars,
  timing, and the arithmetic-load breakdown (see
  [Math & Numbers and mental arithmetic](#math--numbers-and-mental-arithmetic)).
- Assisted attempts (`c!`, `c!!`) are handled inside the generated
  section: listed separately there, not counted in its accuracy and not
  scheduled in its review queue.
- Batch calibration: expected accuracy of a batch = sum over its answered
  questions of your real FE-B accuracy in that question's topic. A batch
  with ≥ 10 answered questions is flagged "too easy" when actual − expected
  > +20 pp, "too hard" when < −20 pp. Shown in the generated section and
  `gen list`; feeds back into `gen prompt` (difficulty hint for the next
  batch). Calibration only reads real accuracy; nothing is written back.
- `history`, `sessions`, `topics`, `tags`, `reset` accept `--source`;
  `reset exam:GEN-0003_FE-B` works as today.
- Schema changes: `attempts.assisted BOOLEAN NOT NULL DEFAULT FALSE`;
  table `question_reports(question_id, reason, created_at)`.

## Math & Numbers and mental arithmetic

Math & Numbers is the largest code topic (25/80 real questions, plus 5
Math & Data Science), and the user cannot do arithmetic reliably, not even
subtraction. Many of these questions can be answered either by computing
values or by recognising the structure (loop bounds, which variable
accumulates, which formula the program implements, off-by-one patterns).

Math and arithmetic-heavy questions stay in every batch: they are a real
part of the exam. Every generated code question gets a tag for the mental
arithmetic it needs to answer:

| Tag | Meaning |
|---|---|
| `arith-none` | answerable from structure alone: which blank completes the formula, loop or condition |
| `arith-light` | a few one-digit steps or comparisons |
| `arith-heavy` | tracing values through several steps, multi-digit arithmetic, real numbers |

The generator sets the tag and the checker sanity-checks it (a `trace`
question with a numeric answer cannot be `arith-none`).

Strategy: answer by elimination instead of calculation where possible.
The explanation of every `arith-light` and `arith-heavy` question has a
section `### Without calculating` that shows how to rule out options from
the code alone: unused or consumed variables, loop bounds and direction,
which variable accumulates, types (an integer blank cannot take a real
expression), structure of the formula in the stem, off-by-one patterns,
options that break a stated constraint. When no option can be ruled out
that way, the question gets the tag `skip-candidate` and the section says
so; practising these teaches recognising a question to skip fast in the
real exam. The checker rejects an `arith-light`/`arith-heavy` question
without the section.

The generated summary shows accuracy and timing per arithmetic tag and
for `skip-candidate`, so the user sees which kind works for them.

Math knowledge is tagged separately from arithmetic effort: `math-knowledge`
marks a question that needs math or domain knowledge the stem does not
spell out (triangle inequality, Pythagoras, primes, series, Markov chains,
statistics formulas). Such a question is difficulty 3, never sits in
Q1–Q3 (those test basics: conditions, loops, arrays, as in the real
exams' opening questions), states an example call in the stem, and its
explanation starts with `### Without the math`: how to eliminate options
without knowing the math, above all by running the stem's example
through each option. The checker enforces all three.

## MCP

| Tool | Change |
|---|---|
| `get_next_question`, `get_question` | new input `source` (default `real`); for text questions return `format: "text"`, `text` (rendered plain text, program in a code block), `blanks`, `options`, `status`; no image. Tool description: relay `text` verbatim. |
| `preview_option` (new) | `{questionId, option, run}` → program with the option filled; with `run`, output of the stem examples. Marks the session's next answer to that question as assisted. |
| `submit_answer` | unchanged input; result adds `optionReport` for generated questions and records `assisted`. |
| `report_question` (new) | `{questionId, reason}` → `disputed`. |
| `get_progress_summary`, `get_history`, `get_sessions`, `get_exam` | `source` filter (default `real`); with `generated`, the summary is the generated section with batch flags and the arithmetic-load breakdown. |
| `list_topics` | adds `generatedExams` with status counts. |

Generation through MCP (`generation_brief`, `import_generated_batch`) is
possible later with the same core functions; the CLI and skill come first.

## Interpreter notation

The checker can only accept notation the interpreter parses. All notation
seen in real FE-B programs is added before the first batch (see
`pseudo/doc.go`): math built-ins and phrases (`pow`, `sqrt`, `abs`,
`floor`, `log`, `max`, `min`, `square root of`, `absolute value of`,
`raised to the power of`, `squared`, `x²`, `π`, `-∞`), string built-ins
(`split`, `length`, `getChar`, `findSubstring`), `swap`, labelled loop
exits (`// α`, `exit the for block marked α`), 0-based arrays and real
division as stem options, `{n zeros}`, `{N undefined}`, `prepend`,
appending to strings, `exists in`, bitwise operators with the 8-bit type
and binary literals, class inheritance, and seeded `random_int`.

Left out on purpose (rewritten when transcribing, never generated): prose
initialisers that refer to text or figures, hexadecimal `7FF(16)` (stem
only), and exam typos such as `=` for `←`.

## Implementation steps

Done: interpreter notation (see [Interpreter notation](#interpreter-notation)), phase 1 and phase 2.

Phase 1 (code questions):

1. `examdata`: text question types (`Text`, blocks, options, verify, status) and batch `generated` metadata.
2. `core`: load `<dataDir>/generated/*.json`, `IsGenerated`, image lookup skipped for text questions.
3. `pseudo`: exported token stream (highlighting and dedup).
4. New package `subjectb`: blank substitution with statement-block indentation, tests using real questions from `pseudo/testdata` rewritten in the schema.
5. `subjectb`: checker (reference, stem checks, random cases, uniqueness, per-option report; `arrayBase`, `realDivision`, seed).
6. `subjectb`: `lineLimit` checks via the tracer.
7. `gen check` command.
8. `subjectb`: dedup fingerprints; wire into `gen check`.
9. `gen import` and `gen list`.
10. `gen prompt` (brief, slot plan, exemplars, avoid-list, arithmetic-load tags).
11. `gen review` blind-review prompt for code questions; Claude Code skill `generate-subject-b`.
12. `termui`: text question renderer (blocks, tables, answer grid).
13. `termui`: pseudocode highlighter; `--highlight` flag and `hl` toggle.
14. Practice loop: text questions, `c?` fill preview.
15. Migration `attempts.assisted`; `c!` run and `c!!` trace preview.
16. `x` report, `question_reports` table, exclusion from selection and stats.
17. `Source` in `ScopeFilter`/`QuestionFilter`, default `real` in every existing view, review queue and weak mode.
18. Summary "Generated Subject B" section, its own review queue and weak mode, batch calibration flags, arithmetic-load breakdown.
19. `--source` for history, sessions, topics, tags, reset.
20. MCP: text payload and `source` in `get_next_question`/`get_question`.
21. MCP: `preview_option`, `report_question`, `optionReport`, generated summary.
22. First batch `GEN-0001_FE-B` (16 code questions), generated through the pipeline and imported with `gen import`; local only, not committed.

Phase 2 (security, after phase 1 is complete):

23. Security blocks: `box`, tables with blanks in cells, `sequence` (numbered messages), `topology` (zones, nodes, links), `diagram` (components and arrows); renderer for each.
24. Security schema rules in `gen check` (rationale per option, 1–3 blanks in the description, 4/6/9-option grids, no program, status never `verified`); `gen import` keeps security questions `unverified` until reviewed.
25. `gen review` blind-review prompt (separate reviewer prompt, no generator reasoning) and `--import` of verdicts; status handling.
26. Hidden reference programs for computable security parts.
27. `gen prompt --phase security`; `gen merge` fills Q17–Q20 of existing batches; duration becomes 100 min.
28. MCP: security text payload with status marker.

## Decided

- Explanations: written by the generating session, plus the automatic
  per-option report. No second review session for code explanations for
  now (token budget).
- Math & Numbers strategy: see
  [Math & Numbers and mental arithmetic](#math--numbers-and-mental-arithmetic).
