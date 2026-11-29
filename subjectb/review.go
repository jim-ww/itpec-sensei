package subjectb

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
