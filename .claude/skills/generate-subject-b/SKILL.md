---
name: generate-subject-b
description: Generate, verify, blind-review and import a batch of FE Subject B code questions (GEN-000n_FE-B) for itpec-sensei. Use when asked to generate a new generated-question batch or to regenerate failing questions of one.
---

# Generate a Subject B batch

Design: `docs/generated-subject-b.md`. Batches are local only: never
commit a batch file. Run the CLI from the repo as `go run . …` (or
`itpec-sensei …` when installed). Work files go in a scratch directory,
not the repo.

Generation and review both use Claude Opus, in separate sessions with
separate prompts. The reviewer never sees the generator's reasoning,
answer letters, explanations, tags, references or check reports.

## 1. Brief

    go run . gen prompt --out <scratch>/GEN-000n_FE-B.json > <scratch>/brief.md

Without `--batch` the next unused number is taken. The brief contains the
slot plan (topic, type, blanks, options, correct letter per question), the
schema, exemplars, the supported notation and the do-not-repeat list.

## 2. Generate

Start a fresh Opus subagent (Agent tool, model opus) whose prompt is:
"Read <scratch>/brief.md and follow it exactly. Write the batch file to
<scratch>/GEN-000n_FE-B.json. Run `go run . gen check <file>` in
<repo> and fix every failing question until all pass. Report only the
final check summary." A batch is usually written in two halves (Q1–Q8,
Q9–Q16) by two generator sessions, each from its own
`gen prompt --slots …` brief and part file; join them with

    go run . gen merge <scratch>/GEN-000n_FE-B.part1.json <scratch>/GEN-000n_FE-B.part2.json -o <scratch>/GEN-000n_FE-B.json

## 3. Check

    go run . gen check <scratch>/GEN-000n_FE-B.json

Every question must pass (exactly one matching option, equal to the
answer; dedup rules; static rules). For failures, send the check output for
those questions to the generator session (SendMessage) and ask it to fix
only them. If a slot keeps failing, regenerate it from
`go run . gen prompt --batch GEN-000n_FE-B --slots <n>` in a new
generator session. Repeat until all pass.

## 4. Blind review

    go run . gen review <scratch>/GEN-000n_FE-B.json > <scratch>/review-prompt.md

Start a second, fresh Opus subagent with only: "Read
<scratch>/review-prompt.md and do what it says. Do not open any other
file." Compare its letter per question with the batch's answers:

- same letter and `defensible: none` and `missing: none` → keep;
- otherwise send the reviewer's block for that question (not the
  reviewer's chosen letter if it differs, only its reasoning about the
  ambiguity) to the generator session, have it repair the question, rerun
  `gen check`, and blind-review the repaired questions again in a new
  reviewer session.

Record the verdicts in the batch (the reviewer's answer saved to a file):

    go run . gen review --import <scratch>/verdicts.txt <scratch>/GEN-000n_FE-B.json

Disputed questions are repaired as above; their re-review is imported
the same way.

Wording notes are fixed when cheap. Code explanations are not reviewed
(token budget).

## 5. Import

    go run . gen import <scratch>/GEN-000n_FE-B.json
    go run . gen list

`gen import` re-runs the checker and writes the batch with per-option
reports to `<data dir>/generated/`. Practise it:

    go run . practice --exam GEN-000n_FE-B --order sequential --time-limit 80m

## Security questions (Q17–Q20)

Added to a batch after its code questions, keeping the batch name:

    go run . gen prompt --phase security --batch GEN-000n_FE-B --out <scratch>/GEN-000n_FE-B.security.json > <scratch>/brief-sec.md

A fresh Opus generator session writes the part file from that brief and
runs `gen check` on it until all pass (security questions show "not
machine-verified, needs review"; computable parts are verified). Then a
fresh reviewer session that never saw the brief:

    go run . gen review --kind security <scratch>/GEN-000n_FE-B.security.json > <scratch>/review-sec.md
    go run . gen review --import <scratch>/verdicts-sec.txt <scratch>/GEN-000n_FE-B.security.json

Disputed questions go back to the generator session with the reviewer's
reasoning (not its letter), then to a new reviewer session, until all
four are `reviewed`. Merge and re-import:

    go run . gen merge <scratch>/GEN-000n_FE-B.json <scratch>/GEN-000n_FE-B.security.json
    go run . gen import --replace <scratch>/GEN-000n_FE-B.json

## Report

Say which commands ran, how many check/review rounds were needed, and
which questions were changed after review.
