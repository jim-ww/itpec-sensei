package subjectb

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

// securityThemes are the four security slots of a batch (see
// docs/generated-subject-b.md, Composition), each with the scenarios the
// real exams use for it.
var securityThemes = []string{
	"authentication and passwords: password guessing, brute force, credential stuffing, password policy, multi-factor authentication, account lockout, password entropy calculation, log pattern classification",
	"cryptography and keys: which key (sender's/recipient's, public/private, common/session key) is used in each step, digital signatures, hybrid encryption, PKI and certificates, hashing vs encryption",
	"web attacks or secrets handling: SQL injection, XSS, CSRF, WAF, input validation, API keys or tokens in repositories or client code, secret scanning, key rotation",
	"incident response or access control: ransomware or leak response, backups, least privilege, access-rights matrix, network zones (DMZ/internal), choosing prevention vs detection vs recovery measures, social engineering",
}

// figureKinds are the non-text elements a security question can carry;
// every batch has at least one table and one diagram.
var figureKinds = []string{
	"a table with a blank in a cell (actions taken, measures, access rights, findings or log entries)",
	"a diagram in text form: a sequence block (numbered messages), a topology block (zones, nodes, links) or a diagram block (components and connections)",
	"a framed message (box block): an email, an incident notice or a log excerpt",
	"only paragraphs and a bullet list of requirements or findings",
}

// PlanSecurity returns the slot plan for Q17–Q20 of batch number n:
// themes in a shuffled order, the figure each question carries, blank
// and option counts and answer letters.
func PlanSecurity(n int) []Slot {
	rng := rand.New(rand.NewPCG(uint64(n), 17))
	themes := append([]string(nil), securityThemes...)
	figures := append([]string(nil), figureKinds...)
	rng.Shuffle(len(themes), func(i, j int) { themes[i], themes[j] = themes[j], themes[i] })
	rng.Shuffle(len(figures), func(i, j int) { figures[i], figures[j] = figures[j], figures[i] })
	slots := make([]Slot, 4)
	for i := range slots {
		s := Slot{ID: 17 + i, Topic: SecurityTopic, Type: "security", Blanks: 2, Options: 6,
			Content: themes[i] + "; carries " + figures[i]}
		switch r := rng.IntN(10); {
		case r < 3:
			s.Options = 9 // 3×3
		case r < 4:
			s.Blanks, s.Options = 1, 4
		}
		s.Answer = string(rune('a' + rng.IntN(s.Options)))
		slots[i] = s
	}
	return slots
}

// SecurityBrief returns the generation prompt for Q17–Q20 of one batch.
func SecurityBrief(in BriefInput) string {
	var plan strings.Builder
	for _, s := range in.Slots {
		plan.WriteString("- " + s.String() + "\n")
	}
	avoid := "(none yet)"
	if len(in.Avoid) > 0 {
		avoid = "- " + strings.Join(in.Avoid, "\n- ")
	}
	return strings.NewReplacer(
		"{{examId}}", in.ExamID,
		"{{createdAt}}", in.CreatedAt,
		"{{path}}", in.Path,
		"{{briefVersion}}", fmt.Sprint(BriefVersion),
		"{{plan}}", plan.String(),
		"{{avoid}}", avoid,
		"{{notation}}", "",
	).Replace(securityBriefTemplate)
}

const securityBriefTemplate = `# Write generated FE Subject B security questions: batch {{examId}}

You write practice questions for the ITPEC Fundamental IT Engineer exam,
Subject B (new format, 2024 onward), questions Q17–Q20 (information
security). Write them to {{path}} as one JSON file in the schema below.
No program can check these questions: a blind reviewer in a separate
session answers each one without your answer key, and a question is
accepted only if the reviewer picks your answer and finds no second
defensible option and no missing clue. Write every question so that
exactly one option is defensible from the scenario's stated facts.

## Format rules (never break these)

- Only the new Subject B format: one scenario, one answer group, one
  answer letter. Never the old FE-PM format (case studies with
  Subquestion 1/2, one answer group per blank). The checker rejects it.
- Blanks ⟦A⟧ ⟦B⟧ (⟦C⟧ rarely) in the description: in a paragraph, a list
  item, a table cell or a figure label. No program.
- Options are a Cartesian product of per-blank candidates in a fixed
  order, first blank varying slowest: 3×2 = 6 (most common), 3×3 = 9, or
  2×2 = 4; with one blank, 4 options. Every row distinct.
- The correct option is the letter given in the slot plan.
- Every option has a "rationale": one or two sentences on why it is right
  or wrong, naming the scenario fact that decides it. It is shown to the
  candidate after answering and never to the reviewer.

## Style (from the real exams)

- Company named by a letter (Company X, Company S, …) and staff as Mr. T,
  Ms. A, Mr. K; a neutral business setting (online shop, trading company,
  software house, university lab, clinic, logistics firm).
- Narrative of 1–4 short paragraphs, often followed by a dash or bullet
  list of requirements, findings or considerations. Findings may include
  distractor clues that rule options out ("the anti-virus definitions
  were up to date", "the server must not be stopped for more than one
  hour a week").
- The description ends with a sentence that holds the blanks, e.g.
  "The incident was caused by ⟦A⟧. They proposed ⟦B⟧ as a countermeasure."
  "To prevent similar incidents, ⟦A⟧. Additionally, to detect them quickly, ⟦B⟧."
  "This time, the log entries must be ⟦A⟧ and then ⟦B⟧."
- Instruction: "From the answer group below, select the most appropriate
  combination of answers to be inserted into ⟦A⟧ and ⟦B⟧ in the
  description." (one blank: "select the most appropriate answer to be
  inserted into ⟦A⟧ in the description.")
- Options are short noun phrases or full sentences of up to ~20 words.
- Distractors (use these): right category but wrong threat (database
  encryption against SQL injection, HTTPS against password guessing);
  prevention offered where detection is asked (and vice versa); an
  impractical overreaction (abolish e-mail, prohibit all SNS use); an
  option that contradicts a stated constraint or finding; key ownership
  swaps (sender's/recipient's, public/private). The decisive fact for
  every blank must be stated in the scenario, so knowledge plus careful
  reading gives exactly one answer.
- Computable parts (password entropy ⌊L × log₂R⌋, counting log entries
  per pattern, permutations of an access matrix): give the formula or the
  data in the stem and add a hidden verify object (below); tag
  arith-light or arith-heavy and add a "### Without calculating" section
  to the explanation.

## Figures and tables in text form

The candidate reads the question in a terminal, so figures are blocks:
- {"table": {"caption": "Table 1 Actions taken by Mr. T", "header": [...], "rows": [[..., "⟦A⟧"]]}}
  (log tables: Timestamp | Source IP | User ID | Event | Result)
- {"box": "From: support@…\nSubject: …\n\n…"} a framed message (email, notice, SQL template)
- {"list": ["…", "…"]} requirements or findings
- {"formula": "E = ⌊L × log₂(R)⌋"}
- {"sequence": {"caption": "Figure 1 File transfer", "messages": [{"from": "Client", "to": "Server", "label": "Upload(⟦A⟧(file, KDF(password)))"}]}}
- {"topology": {"caption": "Figure 1 Network of Company X", "zones": [{"name": "DMZ", "nodes": ["Web server", "Mail server"]}], "links": [{"from": "Firewall", "to": "Internet", "label": "…"}]}}
- {"diagram": {"caption": "Figure 1 Architecture", "components": ["Browser", "  Local storage", "API server"], "arrows": [{"from": "Browser", "to": "API server", "label": "HTTPS"}], "notes": ["* marks where the token is stored"]}}
  components form an indented tree (two spaces per level = inside the component above).
Refer to figures and tables by caption in the text ("as shown in Figure 1").

## Explanation and tags

The explanation (markdown) says what decides each blank, citing the
scenario's facts, and why each distractor fails. Tags: first the theme
(credential-stuffing, hybrid-encryption, sql-injection, least-privilege,
…, lowercase with hyphens), then 1–3 concept tags (authentication,
public-key-cryptography, web-security, incident-response, access-control,
…), then arith-light/arith-heavy only for computable parts. "difficulty":
2, or 3 for questions tagged arith-light/arith-heavy (the checker
recomputes it). One theme at most once per batch.

## Slot plan for {{examId}}

{{plan}}
## Do not repeat these questions (real exams and earlier batches)

Same theme in a different scenario is fine; the exact scenario, company
setting and option set are not.

{{avoid}}

## Batch file

{"examId": "{{examId}}",
 "examInfo": {"exam": "Fundamental IT Engineer Examination (Subject B, generated)", "totalQuestions": 4, "durationMinutes": 20},
 "generated": {"format": 1, "createdAt": "{{createdAt}}", "generator": "claude-opus", "briefVersion": {{briefVersion}}, "phase": "security"},
 "questions": [ … ]}

Each question: {"id": 17, "answer": "d", "explanation": {"topic":
"Security Scenarios", "explanation": "markdown"}, "tags": [...], "text":
{"kind": "security", "type": "security", "difficulty": 2, "instruction":
…, "blocks": [...], "blanks": ["A", "B"], "options": [{"label": "a",
"fill": {"A": "…", "B": "…"}, "rationale": "…"}, …], "status":
"unverified"}}. Add "verify" only for a computable part:
{"reference": "○integer: entropy()\n  return …", "derive": [{"blank": "A",
"call": "entropy()", "take": "return"}]} — the reference is pseudocode
(○ functions, ← assignment, ÷ mod, floor, log) computing the blank's
value from the stem's data; the correct option's fill must equal it and
no other option's may.

Check the file with the command you were given until every question
passes.
`
