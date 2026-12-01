# itpec-sensei

A local-first CLI for practicing ITPEC exam questions (Fundamental IT Engineer / IT
Passport) — study standalone from the terminal, or hand it to any MCP-compatible AI
assistant (Claude Code, Codex CLI, or any other) to run a practice session through chat.

![itpec-sensei practice session](.github/screenshot.png)

## Features

- Timed practice sessions with per-question or whole-session limits
- Review mode (revisit questions you got wrong) and weak-topic-weighted mode
- Progress tracking: streaks, per-topic accuracy, per-exam coverage, activity heatmap — stored locally
- MCP server so an AI assistant can run practice sessions with you conversationally

## Installation

### Run with Nix

    nix run github:jim-ww/itpec-sensei

or add it to your profile / flake inputs and run `itpec-sensei` directly:

```nix
{
  inputs.itpec-sensei.url = "github:jim-ww/itpec-sensei";
  # then reference inputs.itpec-sensei.packages.${system}.default
}
```

### From source

    go install github.com/jim-ww/itpec-sensei@latest

On first run, itpec-sensei asks for consent to download the question bank
(~350MB) from this repo's GitHub releases into your local data directory. Run
`itpec-sensei data` any time to check for and pull updates.

## CLI Usage

    itpec-sensei
    itpec-sensei --topic "Databases" --period week   # combine --topic/--tags/--exam/--part to narrow the summary
    itpec-sensei --started-exams                     # hide exams you haven't seen a single question from

Show progress summary: streaks, review-queue count, per-topic accuracy, per-exam coverage (distinct questions seen out of each exam's total) plus its accuracy.

    itpec-sensei practice
    itpec-sensei practice --part am --limit 5   # practice 5 FE questions (Morning part)
    itpec-sensei practice --exam 2025A_FE-A --order sequential --time-limit 90m   # simulate the real exam, in order, under a time limit
    itpec-sensei practice --topic "Databases" --limit 10   # drill just one topic
    itpec-sensei practice --topic "Databases" --tags normalization --unanswered   # only questions you've never answered

Start a practice session — default, a quick drill, or a full timed mock exam.
`--topic`/`--tags`/`--exam`/`--part` combine freely (AND across them, `--tags` matches ANY of the given tags).

    itpec-sensei sessions --incomplete
    itpec-sensei practice --continue      # resume the most recent not-completed session, exactly where it left off
    itpec-sensei practice --continue=42   # resume session 42 specifically
    itpec-sensei practice --repeat 42     # start a new session with the same exam/topic/mode/limits as session 42

List sessions that never finished cleanly, then resume or repeat one.

    itpec-sensei sessions --delete 42

Permanently delete a session and its attempts (prompts for confirmation; pass `--yes` to skip it).

    itpec-sensei topics

List all known topics (valid values for `--topic`).

    itpec-sensei history
    itpec-sensei sessions
    itpec-sensei history --exam 2025A_FE-A --tags cache-memory   # same combinable topic/tags/exam/part filters as practice

List past individual answers, or past practice sessions.

Run `itpec-sensei <command> --help` for the full flag list on any subcommand.

## Pseudocode (Subject B)

Run programs written in the Subject B pseudocode notation, e.g. to check your
answer to a question by filling the blank in and running it:

    itpec-sensei pseudo run search.pseudo
    itpec-sensei pseudo run search.pseudo --call 'binarySearch({1, 2, 3, 4, 5, 6}, 5, 1, 6)'

`--call` (`-c`) evaluates a call after the file's top-level code ran and prints
the result. Use `-` as the file to read from stdin.

    itpec-sensei pseudo trace search.pseudo -c 'binarySearch({1, 2, 3, 4, 5, 6}, 5, 1, 6)'

Prints every executed line with the variables, array elements and fields it
changed, condition results (for loops also show the bound check, e.g.
`→ false (6 ≤ 5)`), output and calls/returns indented by call depth — compare
it with your own hand trace to find where they diverge.

```
   1 │ → call binarySearch({1, 2, 3, 4, 5, 6}, 5, 1, 6)
   3 │     integer: mid
   4 │     if (low > high)                         → false
   7 │     mid ← integer part of ((low + high) ÷ 2)  mid: undefined → 3
   9 │     if (arr[mid] > target)                  → false
  12 │     elseif (arr[mid] < target)              → true
  13 │       output "call"                         output: call
```

The notation follows the exam: `○integer: f(integer array: a)` definitions,
`←` (or `<-`), `× ÷ mod ≠ ≤ ≥` (or `* / != <= >=`), 1-based arrays and `{1, 2, 3}`
literals, `if/elseif/else/endif`, `while/endwhile`, `do … while`,
`for (increase i from 1 to n by 1)`, `undefined`, `/* */` and `//` comments, and
the phrases exams use (`the number of elements in a`, `integer part of x`,
`the i-th character of string s`, `exit the while block`, `p is undefined`).
Classes, which exams only describe in tables, are declared with
`class Name … endclass`. See [pseudo/doc.go](pseudo/doc.go) for the full syntax
and semantics, and [pseudo/testdata](pseudo/testdata) for real exam programs.

## Generated Subject B questions

Practice beyond the five real new-format exams with generated Subject B
batches (`GEN-0001_FE-B`, …): 16 code questions and 4 security questions,
100 minutes, like the real exam. Each batch is written by Claude Opus from
`itpec-sensei gen prompt`. A code question is accepted only if a checker
runs every option through the pseudocode interpreter and exactly one
matches a hidden reference solution. Security questions can't be run, so
a separate blind-review session answers each one without the key; they
are marked `[reviewed, not machine-verified]` once it agrees. Batches live in
`<data dir>/generated/`, which `itpec-sensei data` never touches, and
their stats never mix with real questions.

    itpec-sensei gen check GEN-0002_FE-B.json    # verify a batch file
    itpec-sensei gen review --import verdicts.txt GEN-0002_FE-B.json   # record a blind review
    itpec-sensei gen import GEN-0002_FE-B.json   # check again and add it
    itpec-sensei gen import ../gen-batches/      # every .json in a dir (several files work too)
    itpec-sensei gen list
    itpec-sensei practice --exam GEN-0002_FE-B --order sequential --time-limit 100m   # like the real exam
    itpec-sensei practice --source generated --order weak
    itpec-sensei --source generated              # the generated stats section

While answering: `c?` shows the program with option c filled in, `c!`
runs the stem's examples with it and `c!!` traces it (both mark the answer
as assisted, and are off in a timed sequential run), `hl` toggles syntax
highlighting, `x` reports a broken question. The Claude Code skill
`.claude/skills/generate-subject-b` runs the whole pipeline; see
[docs/generated-subject-b.md](docs/generated-subject-b.md).

## MCP Server

Lets an AI assistant fetch questions, submit your answers, and read your progress —
grading always happens locally, the AI just relays what you say.

### Local (stdio)

For Claude Code:

    claude mcp add --transport stdio --scope user itpec-sensei -- itpec-sensei serve

### Remote (via ngrok)

For AI clients that can't spawn a local process (e.g. browser-based chat), expose the
server through an ngrok tunnel:

    NGROK_AUTHTOKEN=<your-ngrok-token> NGROK_RESERVED_URL=<your-ngrok-reserved-url> itpec-sensei serve --ngrok --remote

Get an authtoken at https://dashboard.ngrok.com/get-started/your-authtoken.
`NGROK_RESERVED_URL` is optional, but pins the tunnel to a fixed domain so your
client's configured URL doesn't change every time you restart the server.

## Support

If itpec-sensei helped you pass, a coffee's always appreciated:

**Monero (XMR)**
```
83YGRqP8uHed6NeegZQeX9ccCxbzoRHHEEi7pTwk4aqdJZEVXXA6NWtetnsEM2v33zFBBt3Rp6DNhU9qhJEGPspU14yN8t7
```

## License

[AGPLv3](LICENSE). Free to use, study, share, and modify — provided you keep the same freedoms for others.
