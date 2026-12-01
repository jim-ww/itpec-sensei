package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"github.com/spf13/cobra"

	"github.com/jim-ww/itpec-sensei/examdata"
	"github.com/jim-ww/itpec-sensei/subjectb"
	"github.com/jim-ww/itpec-sensei/termui"
)

func newGenReviewCmd(app *App) *cobra.Command {
	var number int
	var kind, verdicts string
	cmd := &cobra.Command{
		Use:   "review <batch.json>",
		Short: "Print a blind-review prompt, or import a reviewer's verdicts",
		Long: `Prints the reviewer instructions and every question as practice shows it:
no answer, explanation, tags, reference or report. Give the output to a
fresh session that never saw the generator's work. Code and security
questions get separate instructions; review them in separate sessions
with --kind.

With --import, reads the reviewer's answer and records it in the batch
file: a reviewer who picks the answer and finds no defensible
alternative or missing clue confirms the question (security questions
become "reviewed"); otherwise the question becomes "disputed" and goes
back to a generator session.`,
		Args: cobra.ExactArgs(1),
		Example: `  itpec-sensei gen review --kind security GEN-0002_FE-B.json > review.md
  itpec-sensei gen review --import verdicts.txt GEN-0002_FE-B.json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := readBatch(args[0])
			if err != nil {
				return err
			}
			if verdicts != "" {
				return importVerdicts(d, verdicts, args[0])
			}
			sections := []struct {
				kind, prompt string
			}{{examdata.KindCode, subjectb.ReviewPrompt}, {examdata.KindSecurity, subjectb.SecurityReviewPrompt}}
			for _, s := range sections {
				if kind != "" && kind != s.kind {
					continue
				}
				var qs []examdata.Question
				for _, q := range d.Questions {
					if q.Text != nil && q.Text.Kind == s.kind && (number == 0 || q.ID == number) {
						qs = append(qs, q)
					}
				}
				if len(qs) == 0 {
					continue
				}
				fmt.Print(s.prompt + "\n")
				for _, q := range qs {
					fmt.Printf("## Q%d\n\n", q.ID)
					fmt.Println(termui.RenderQuestion(q.Text, termui.QuestionStyle{Width: 100}))
				}
			}
			return nil
		},
	}
	cmd.Flags().IntVarP(&number, "question", "q", 0, "only this question number")
	cmd.Flags().StringVar(&kind, "kind", "", "only code or security questions (default: both, each with its own instructions)")
	cmd.Flags().StringVar(&verdicts, "import", "", "file with the reviewer's answer to record in the batch")
	return cmd
}

// importVerdicts records a reviewer's verdicts in the batch file at path.
func importVerdicts(d *examdata.ExamData, verdictsPath, path string) error {
	raw, err := os.ReadFile(verdictsPath)
	if err != nil {
		return err
	}
	verdicts, err := subjectb.ParseVerdicts(string(raw))
	if err != nil {
		return fmt.Errorf("%s: %w", verdictsPath, err)
	}
	var disputed []int
	for i := range d.Questions {
		q := &d.Questions[i]
		v, ok := verdicts[q.ID]
		if !ok || q.Text == nil {
			continue
		}
		if !subjectb.ApplyVerdict(q, v) {
			disputed = append(disputed, q.ID)
		}
		fmt.Printf("q%d %s (reviewer %s, answer %s)\n", q.ID, q.Text.Status, v.Answer, q.SimpleAnswer)
	}
	for id := range verdicts {
		if !slices.ContainsFunc(d.Questions, func(q examdata.Question) bool { return q.ID == id }) {
			fmt.Printf("q%d: no such question, verdict ignored\n", id)
		}
	}
	out, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, append(out, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Printf("%d verdicts recorded in %s, %d disputed %v\n", len(verdicts), path, len(disputed), disputed)
	return nil
}
