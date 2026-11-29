package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jim-ww/itpec-sensei/subjectb"
	"github.com/jim-ww/itpec-sensei/termui"
)

func newGenReviewCmd(app *App) *cobra.Command {
	var number int
	cmd := &cobra.Command{
		Use:   "review <batch.json>",
		Short: "Print a blind-review prompt: the questions as the user sees them, no answers",
		Long: `Prints the reviewer instructions and every question as practice shows it:
no answer, explanation, tags, reference or report. Give the output to a
fresh session that never saw the generator's work.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := readBatch(args[0])
			if err != nil {
				return err
			}
			fmt.Print(subjectb.ReviewPrompt + "\n")
			for _, q := range d.Questions {
				if number > 0 && q.ID != number || q.Text == nil {
					continue
				}
				fmt.Printf("## Q%d\n\n", q.ID)
				fmt.Println(termui.RenderQuestion(q.Text, termui.QuestionStyle{Width: 100}))
			}
			return nil
		},
	}
	cmd.Flags().IntVarP(&number, "question", "q", 0, "only this question number")
	return cmd
}
