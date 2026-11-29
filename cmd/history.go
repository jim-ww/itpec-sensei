package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jim-ww/itpec-sensei/core"
	"github.com/jim-ww/itpec-sensei/termui"
)

// newHistoryCmd implements `itpec-sensei history [--scope=...] [--limit=N]`
// and, via --undo, `itpec-sensei history --undo [--session=N]`.
func newHistoryCmd(app *App) *cobra.Command {
	var topic, examID, part, order string
	var tags []string
	var limit int
	var undo bool
	var session int64
	var showCorrect bool
	var source string

	cmd := &cobra.Command{
		Use:   "history",
		Short: "List past attempts (newest first)",
		Args:  cobra.NoArgs,
		Example: `  itpec-sensei history
  itpec-sensei history --undo`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			c := app.Core
			if order != "newest" && order != "oldest" {
				return fmt.Errorf("invalid --order %q, expected newest or oldest", order)
			}

			if undo {
				r, err := c.UndoLastAnswer(ctx, session)
				if err != nil {
					return fmt.Errorf("undo last answer: %w", err)
				}
				result := "correct"
				if !r.Correct {
					result = "wrong"
				}
				fmt.Printf("Undone: %s (%s), answer %q, %s, answered %s\n",
					r.QuestionID, r.Topic, r.Answer, result, r.AnsweredAt.Local().Format("2006-01-02 15:04:05"))
				return nil
			}

			scope, err := scopeFromFlags(topic, examID, part, tags)
			if err != nil {
				return err
			}
			if scope.Source, err = core.ParseSource(source); err != nil {
				return err
			}
			if !cmd.Flags().Changed("source") {
				scope.Source = ""
			}
			records, err := c.GetHistory(ctx, scope, core.HistoryOrder(order), limit)
			if err != nil {
				return fmt.Errorf("get history: %w", err)
			}

			fmt.Printf("itpec-sensei — attempt history (scope=%s, order=%s)\n\n", scopeLabel(scope), order)
			if len(records) == 0 {
				fmt.Println("No attempts recorded yet.")
				return nil
			}

			rows := make([][]string, len(records))
			for i, r := range records {
				result := "correct"
				if !r.Correct {
					result = "wrong"
				}
				if r.TimedOut {
					result += "*"
				}
				timeTaken := "—"
				if r.TimeTakenMs > 0 {
					timeTaken = fmt.Sprintf("%.1fs", float64(r.TimeTakenMs)/1000)
				}
				answer := r.Answer
				if showCorrect {
					answer = fmt.Sprintf("%s (%s)", r.Answer, r.CorrectAnswer)
				}
				rows[i] = []string{
					r.AnsweredAt.Local().Format("2006-01-02 15:04:05"),
					r.ExamID, r.Topic, strings.Join(r.Tags, ", "), answer, result, timeTaken, r.QuestionID,
				}
			}
			answerHeader := "Answer"
			if showCorrect {
				answerHeader = "Answer (Correct)"
			}
			termui.PrintTable([]string{"Answered At", "Exam", "Topic", "Tags", answerHeader, "Result", "Time", "Question"}, rows)
			fmt.Println("\n(* = answered after the per-question time limit)")

			return nil
		},
	}

	addScopeFlags(cmd.Flags(), &topic, &examID, &part, &tags, true)
	addSourceFlag(cmd.Flags(), &source)
	cmd.Flags().StringVarP(&order, "order", "o", "newest", "newest | oldest")
	cmd.Flags().IntVarP(&limit, "limit", "l", 20, "max attempts to show (0 = all)")
	cmd.Flags().BoolVar(&undo, "undo", false, "delete the most recent attempt instead of listing history")
	cmd.Flags().Int64Var(&session, "session", 0, "with --undo, only consider this session id (default 0 = most recent across all sessions)")
	cmd.Flags().BoolVar(&showCorrect, "show-correct", false, "show the correct answer letter alongside the given answer")
	return cmd
}
