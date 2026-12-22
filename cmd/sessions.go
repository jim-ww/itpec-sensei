package cmd

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/spf13/cobra"

	"github.com/jim-ww/itpec-sensei/core"
	"github.com/jim-ww/itpec-sensei/termui"
)

// newSessionsCmd implements `itpec-sensei sessions [--scope=...] [--limit=N]`.
func newSessionsCmd(app *App) *cobra.Command {
	var examID, part, order, source string
	var limit int
	var incomplete, realOnly bool
	var deleteID int64
	var yes bool

	cmd := &cobra.Command{
		Use:   "sessions",
		Short: "List past practice sessions (newest first)",
		Args:  cobra.NoArgs,
		Example: `  itpec-sensei sessions --incomplete
  itpec-sensei sessions --real
  itpec-sensei sessions --delete=42`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			c := app.Core
			if order != "newest" && order != "oldest" {
				return fmt.Errorf("invalid --order %q, expected newest or oldest", order)
			}

			if deleteID > 0 {
				return runDeleteSession(ctx, c, deleteID, yes)
			}

			scope, err := scopeFromFlags("", examID, part, nil)
			if err != nil {
				return err
			}
			if scope.Source, err = core.ParseSource(source); err != nil {
				return err
			}
			if !cmd.Flags().Changed("source") {
				scope.Source = ""
			}

			fetchLimit := limit
			if realOnly {
				fetchLimit = 0 // filtered below, then limited
			}
			var records []core.SessionRecord
			if incomplete {
				records, err = c.IncompleteSessions(ctx, fetchLimit)
			} else {
				records, err = c.GetSessions(ctx, scope, core.HistoryOrder(order), fetchLimit)
			}
			if err != nil {
				return fmt.Errorf("get sessions: %w", err)
			}
			if realOnly {
				records = slices.DeleteFunc(records, func(r core.SessionRecord) bool { return !r.ExamLike() })
				if limit > 0 && len(records) > limit {
					records = records[:limit]
				}
			}

			if incomplete {
				fmt.Println("resumable practice sessions")
				fmt.Println()
			} else {
				fmt.Printf("practice sessions (scope=%s, order=%s)\n\n", scopeLabel(scope), order)
			}
			if len(records) == 0 {
				fmt.Println("No sessions recorded yet.")
				return nil
			}

			rows := make([][]string, len(records))
			for i, r := range records {
				score := "—"
				if r.Answered > 0 {
					score = fmt.Sprintf("%d%%", r.Correct*100/r.Answered)
				}
				duration := "—"
				avgTime := "—"
				if r.TimeTakenMs > 0 {
					duration = formatDuration(time.Duration(r.TimeTakenMs) * time.Millisecond)
				}
				if r.Answered > 0 && r.TimeTakenMs > 0 {
					avgTime = fmt.Sprintf("%.1fs", float64(r.TimeTakenMs)/float64(r.Answered)/1000)
				}
				rows[i] = []string{
					fmt.Sprintf("%d", r.ID), r.StartedAt.Local().Format("2006-01-02 15:04:05"), duration, avgTime,
					orDash(r.ExamID), orDash(r.Topic), r.Mode, r.OrderStrategy, score, fmt.Sprintf("%d", r.Answered), orDash(r.ExitReason),
				}
			}
			termui.PrintTable([]string{"ID", "Started At", "Duration", "Avg/Q", "Exam", "Topic", "Mode", "Order", "Score", "Answered", "Exit"}, rows)

			return nil
		},
	}

	addScopeFlags(cmd.Flags(), nil, &examID, &part, nil, false)
	addSourceFlag(cmd.Flags(), &source)
	cmd.Flags().StringVarP(&order, "order", "o", "newest", "newest | oldest")
	cmd.Flags().IntVarP(&limit, "limit", "l", 20, "max sessions to show (0 = all)")
	cmd.Flags().BoolVar(&incomplete, "incomplete", false, "only show sessions that never finished cleanly (interrupted, or killed before it could mark completion) — use to find an id for \"practice --continue\"")
	cmd.Flags().BoolVar(&realOnly, "real", false, "only show sessions run as the real exam is: sequential order under a --time-limit")
	cmd.Flags().Int64Var(&deleteID, "delete", 0, "permanently delete this session and its attempts, instead of listing")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "with --delete, skip the confirmation prompt")
	return cmd
}

// runDeleteSession implements `itpec-sensei sessions --delete=<id> [--yes]`.
func runDeleteSession(ctx context.Context, c *core.Core, sessionID int64, yes bool) error {
	if !yes && !confirm(fmt.Sprintf("This will permanently delete session %d and all its attempts. Continue? [y/N] ", sessionID)) {
		fmt.Println("Aborted.")
		return nil
	}
	if err := c.DeleteSession(ctx, sessionID); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	fmt.Printf("Session %d deleted.\n", sessionID)
	return nil
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}
