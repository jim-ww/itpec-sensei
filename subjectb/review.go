package subjectb

import "github.com/jim-ww/itpec-sensei/examdata"

// StatusMarker is the note shown above a generated question, or "" for a
// machine-verified code question. Security questions say whether a blind
// reviewer confirmed them, since no interpreter can.
func StatusMarker(t *examdata.Text) string {
	switch {
	case t.Status == examdata.StatusReviewed:
		return "reviewed, not machine-verified"
	case t.Status == "" || t.Status == examdata.StatusVerified:
		return ""
	case t.Kind == examdata.KindSecurity && t.Status == examdata.StatusUnverified:
		return "unverified: not reviewed yet"
	}
	return t.Status
}

// ReviewPrompt is the instruction for a blind reviewer session. It is
// written for an exam reviewer, not a question writer, and the reviewer
// gets only what the exam taker sees.
const ReviewPrompt = `# Blind review of FE Subject B practice questions

You are reviewing practice questions for the ITPEC Fundamental IT Engineer
exam, Subject B, before they are given to a candidate. You see each
question exactly as the candidate will: instruction, description, program
and answer group. You do not see an answer key, and nobody will tell you
the intended answer.

For every question:

1. Solve it yourself, the way a careful candidate would: read the
   description, trace the program, check every option. The pseudocode is
   the IPA/ITPEC notation (arrays start at 1 unless the question says
   otherwise, ÷ on integers is integer division unless the question says
   division is real, "integer part of" truncates).
2. Give the one option you consider correct.
3. For every other option, say in a few words why it is wrong.
4. List any second option you could defend as correct, and any clue the
   question needs but lacks (an unstated rule, an ambiguous phrase, a
   table that contradicts the program, an example that doesn't match).
5. Note wording that reads unlike a real exam question.

Answer with one block per question in exactly this form:

Q<n>: <letter>
wrong: a) …; c) …
defensible: none | <letter>: <why>
missing: none | <what>
wording: none | <what>

Stop after the last block.
`

// SecurityReviewPrompt is the instruction for a blind reviewer of
// security questions (Q17–Q20), which no interpreter can check: the
// review is their only validation.
const SecurityReviewPrompt = `# Blind review of FE Subject B information security questions

You are reviewing information security questions (Q17–Q20) for the ITPEC
Fundamental IT Engineer exam, Subject B, before they are given to a
candidate. No program can check these questions, so your review is the
only check they get. You see each question exactly as the candidate
will: instruction, scenario, tables and figures in text form, and the
answer group. You do not see an answer key.

For every question:

1. Solve it as a careful candidate with FE-level security knowledge
   would: read the scenario, the requirements or findings, the tables and
   figures, and decide what goes into each blank.
2. Give the one option you consider correct.
3. For every other option, say in a few words why it is wrong (wrong
   threat, prevention where detection is asked, wrong key owner,
   contradicts a stated constraint, impractical, …).
4. List any second option a well-prepared candidate could defend as
   correct, and any clue the scenario needs but lacks (a requirement that
   decides between two options, a figure that contradicts the text, a
   term used in two senses). Be strict: a question with two defensible
   answers is broken.
5. Note wording that reads unlike a real exam question.

Answer with one block per question in exactly this form:

Q<n>: <letter>
wrong: a) …; c) …
defensible: none | <letter>: <why>
missing: none | <what>
wording: none | <what>

Stop after the last block.
`
