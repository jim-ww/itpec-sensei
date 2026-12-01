package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/fatih/color"
	"golang.org/x/term"

	"github.com/jim-ww/itpec-sensei/core"
	"github.com/jim-ww/itpec-sensei/examdata"
	"github.com/jim-ww/itpec-sensei/subjectb"
	"github.com/jim-ww/itpec-sensei/termui"
)

// highlightToggle switches syntax highlighting of a text question. Not a
// single letter, since every letter up to j can be an option.
const highlightToggle = "hl"

// fullExamSimulation reports whether pf runs a generated batch as the
// real exam does: in order, under a time limit. Highlighting and run
// previews are off there, since the real exam has neither.
func fullExamSimulation(pf practiceFlags) bool {
	return core.IsGenerated(pf.examID) && pf.order == "sequential" && pf.timeLimit > 0 && pf.question == 0
}

func questionStyle(highlight bool) termui.QuestionStyle {
	width := 100
	if w, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil && w > 20 {
		width = min(w, 120)
	}
	return termui.QuestionStyle{Width: width, Colors: !color.NoColor, Highlight: highlight}
}

// showTextQuestion prints a text question with its status marker.
func showTextQuestion(q *core.Question, highlight bool) {
	switch m := subjectb.StatusMarker(q.Text); {
	case q.Text.Status == examdata.StatusReviewed:
		color.New(color.Faint).Printf("[%s]\n", m)
	case m != "":
		color.New(color.FgYellow).Printf("[%s]\n", m)
	}
	fmt.Println(termui.RenderQuestion(q.Text, questionStyle(highlight)))
}

// textCommand handles the non-answer inputs of a text question: the
// highlight toggle and "c?" (show the program with option c filled in).
// It reports whether input was such a command.
// runAllowed is false in a full-exam simulation, where c! and c!! are
// disabled; assisted is set when one of them ran.
func textCommand(q *core.Question, input string, highlight *bool, runAllowed bool, assisted *bool) bool {
	switch {
	case len(input) >= 2 && strings.HasSuffix(input, "!") && len(strings.TrimRight(input, "!")) == 1:
		if !runAllowed {
			fmt.Println("Running options is off in a full-exam simulation.")
			return true
		}
		label := input[:1]
		var trace io.Writer
		if strings.HasSuffix(input, "!!") {
			trace = os.Stdout
			fmt.Printf("\n[Trace of option %s]\n", label)
		}
		previews, err := subjectb.PreviewOption(q.Text, label, trace, !color.NoColor)
		if err != nil {
			fmt.Println(err)
			return true
		}
		*assisted = true
		fmt.Println()
		for _, p := range previews {
			fmt.Printf("%s) %s\n", label, p)
		}
		fmt.Println("(this answer will be recorded as assisted)")
		fmt.Println()
		return true
	case input == highlightToggle:
		*highlight = !*highlight
		state := "off"
		if *highlight {
			state = "on"
		}
		fmt.Printf("Highlighting %s.\n\n", state)
		showTextQuestion(q, *highlight)
		return true
	case strings.HasSuffix(input, "?") && len(input) == 2:
		label := input[:1]
		o := q.Text.Option(label)
		if o == nil {
			fmt.Printf("No option %s.\n", label)
			return true
		}
		program := q.Text.Program()
		if program == "" {
			fmt.Println("This question has no program to fill.")
			return true
		}
		filled, spans, err := subjectb.Fill(program, o.Fill)
		if err != nil {
			fmt.Printf("Cannot fill option %s: %v\n", label, err)
			return true
		}
		fmt.Printf("\n[Program with option %s]\n\n%s\n\n", label, termui.RenderProgram(filled, spans, len(q.Text.Blanks) == 1, questionStyle(*highlight)))
		if rest := descriptionFills(q, o.Fill); rest != "" {
			fmt.Printf("In the description: %s\n\n", rest)
		}
		return true
	}
	return false
}

// descriptionFills lists an option's values for blanks that aren't in the
// program.
func descriptionFills(q *core.Question, fill map[string]string) string {
	inProgram := subjectb.BlanksIn(q.Text.Program())
	var parts []string
	for _, b := range q.Text.Blanks {
		if !contains(inProgram, b) {
			parts = append(parts, b+" = "+fill[b])
		}
	}
	return strings.Join(parts, ", ")
}

// validTextAnswer reports whether answer names an option of q (or is idk).
func validTextAnswer(q *core.Question, answer string) bool {
	return answer == "idk" || q.Text.Option(strings.ToLower(answer)) != nil
}

// printOptionReport shows why each other option is wrong, from the
// checker's report, or for security questions why each option is right or
// wrong, from the generator's rationales.
func printOptionReport(q *core.Question) {
	if q.Text.Kind == examdata.KindSecurity {
		fmt.Println("\nWhy each option is right or wrong:")
		for _, o := range q.Text.Options {
			if o.Rationale != "" {
				fmt.Println(termui.IndentWrap("  "+o.Label+") ", o.Rationale, questionStyle(false).Width))
			}
		}
		return
	}
	if len(q.Text.Report) == 0 {
		return
	}
	fmt.Println("\nWhy the other options fail:")
	for _, r := range q.Text.Report {
		if !r.Matches {
			fmt.Printf("  %s) %s\n", r.Label, r.Reason)
		}
	}
}
