package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"github.com/jim-ww/itpec-sensei/termui"
)

func newGenShowCmd(app *App) *cobra.Command {
	var number int
	var answers, highlight bool
	cmd := &cobra.Command{
		Use:   "show <batch.json>",
		Short: "Render a batch's questions as practice shows them",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := readBatch(args[0])
			if err != nil {
				return err
			}
			st := termui.QuestionStyle{Width: 100, Colors: !color.NoColor, Highlight: highlight}
			for _, q := range d.Questions {
				if number > 0 && q.ID != number || q.Text == nil {
					continue
				}
				fmt.Printf("── Q%d (%s) ──\n\n", q.ID, q.Topic())
				fmt.Println(termui.RenderQuestion(q.Text, st))
				if answers {
					fmt.Printf("Answer: %s   Tags: %v   Difficulty: %d\n", q.SimpleAnswer, q.Tags, q.Text.Difficulty)
					if q.Explanation != nil {
						fmt.Println(q.Explanation.Explanation)
					}
					fmt.Println()
				}
			}
			return nil
		},
	}
	cmd.Flags().IntVarP(&number, "question", "q", 0, "only this question number")
	cmd.Flags().BoolVar(&answers, "answers", false, "also show answer, tags and explanation")
	cmd.Flags().BoolVar(&highlight, "highlight", true, "syntax highlighting of programs and options")
	return cmd
}
