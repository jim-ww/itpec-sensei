package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"github.com/spf13/cobra"

	"github.com/jim-ww/itpec-sensei/examdata"
)

func newGenMergeCmd(app *App) *cobra.Command {
	var out string
	cmd := &cobra.Command{
		Use:   "merge <batch.json> <part.json>...",
		Short: "Merge part files of one batch, such as Q1–Q8 and Q9–Q16, or Q17–Q20 into a code batch",
		Long: `Joins the questions of every file into the first one's batch, sorted by
id; a later file's question replaces one with the same id. Sets
totalQuestions and the duration (5 minutes per question), and marks the
batch phase "security" once it has security questions. Writes to --out,
or over the first file.`,
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			var parts []*examdata.ExamData
			for _, p := range args {
				d, err := readBatch(p)
				if err != nil {
					return err
				}
				parts = append(parts, d)
			}
			d, err := mergeBatches(parts)
			if err != nil {
				return err
			}
			if out == "" {
				out = args[0]
			}
			raw, err := json.MarshalIndent(d, "", "  ")
			if err != nil {
				return err
			}
			if err := os.WriteFile(out, append(raw, '\n'), 0o644); err != nil {
				return err
			}
			fmt.Printf("Wrote %s: %d questions, %d min\n", out, d.ExamInfo.TotalQuestions, d.ExamInfo.DurationMinutes)
			return nil
		},
	}
	cmd.Flags().StringVarP(&out, "out", "o", "", "file to write (default: the first file)")
	return cmd
}

// mergeBatches joins parts of one batch into the first.
func mergeBatches(parts []*examdata.ExamData) (*examdata.ExamData, error) {
	d := parts[0]
	byID := map[int]examdata.Question{}
	for _, p := range parts {
		if p.ExamID != d.ExamID {
			return nil, fmt.Errorf("cannot merge %s into %s", p.ExamID, d.ExamID)
		}
		for _, q := range p.Questions {
			byID[q.ID] = q
		}
	}
	d.Questions = d.Questions[:0]
	security := false
	for _, q := range byID {
		d.Questions = append(d.Questions, q)
		security = security || q.Text != nil && q.Text.Kind == examdata.KindSecurity
	}
	slices.SortFunc(d.Questions, func(a, b examdata.Question) int { return a.ID - b.ID })
	d.ExamInfo.TotalQuestions = len(d.Questions)
	d.ExamInfo.DurationMinutes = 5 * len(d.Questions)
	if security && d.Generated != nil {
		d.Generated.Phase = "security"
	}
	return d, nil
}
