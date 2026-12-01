package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jim-ww/itpec-sensei/core"
	"github.com/jim-ww/itpec-sensei/examdata"
	"github.com/jim-ww/itpec-sensei/subjectb"
)

func newGenImportCmd(app *App) *cobra.Command {
	var replace bool
	cmd := &cobra.Command{
		Use:   "import <batch.json>",
		Short: "Check a batch and copy it into the generated question store",
		Long: `Re-runs gen check, records each question's per-option report and status,
and writes the batch to <data dir>/generated/<examId>.json, where practice
finds it. "itpec-sensei data" never touches that directory.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := readBatch(args[0])
			if err != nil {
				return err
			}
			dest := filepath.Join(generatedDir(app.DataDir), d.ExamID+".json")
			if _, err := os.Stat(dest); err == nil && !replace {
				return fmt.Errorf("%s is already imported; pass --replace to overwrite it (question ids and answer history stay)", d.ExamID)
			} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			corpus, err := loadCorpus(app.DataDir)
			if err != nil {
				return err
			}
			if err := importBatch(d, corpus, dest); err != nil {
				return err
			}
			fmt.Printf("Imported %s (%d questions) to %s\n", d.ExamID, len(d.Questions), dest)
			fmt.Printf("Practice it: itpec-sensei practice --exam %s --order sequential --time-limit %dm\n", d.ExamID, d.ExamInfo.DurationMinutes)
			return nil
		},
	}
	cmd.Flags().BoolVar(&replace, "replace", false, "overwrite an already imported batch with the same exam id")
	return cmd
}

// importBatch checks d and, if it passes, writes it to dest with every
// question's report and status filled in.
func importBatch(d *examdata.ExamData, corpus *subjectb.Corpus, dest string) error {
	if !printCheck(d, corpus, false) {
		return fmt.Errorf("%s: check failed, nothing imported", d.ExamID)
	}
	_, reports := checkBatch(d, corpus)
	for i := range d.Questions {
		t := d.Questions[i].Text
		t.Report = reports[i].Options
		switch {
		case t.Kind == examdata.KindSecurity:
			if t.Status == "" {
				t.Status = examdata.StatusUnverified
			}
		case t.Status != examdata.StatusDisputed:
			t.Status = examdata.StatusVerified
		}
	}
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp := dest + ".tmp"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, dest)
}

func newGenListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List imported generated batches",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			batches, err := loadImported(app.DataDir)
			if err != nil {
				return err
			}
			if len(batches) == 0 {
				fmt.Printf("No generated batches in %s.\n", generatedDir(app.DataDir))
				return nil
			}
			summary, err := generatedSummary(cmd.Context(), app)
			if err != nil {
				return err
			}
			stats := map[string]core.BatchStat{}
			if summary != nil {
				for _, b := range summary.Batches {
					stats[b.ExamID] = b
				}
			}
			for _, d := range batches {
				line := batchLine(d)
				if b, ok := stats[d.ExamID]; ok && b.Answered > 0 {
					line += "  " + batchDetail(b)
				}
				fmt.Println(line)
			}
			return nil
		},
	}
}

// batchLine summarises one batch: id, size, creation date and status counts.
func batchLine(d *examdata.ExamData) string {
	counts := map[string]int{}
	for _, q := range d.Questions {
		if q.Text != nil {
			counts[q.Text.Status]++
		}
	}
	var statuses []string
	for s, n := range counts {
		statuses = append(statuses, fmt.Sprintf("%d %s", n, s))
	}
	sort.Strings(statuses)
	created := ""
	if d.Generated != nil {
		created = d.Generated.CreatedAt
	}
	return fmt.Sprintf("%s  %d questions, %d min  created %s  %s", d.ExamID, len(d.Questions), d.ExamInfo.DurationMinutes, created, strings.Join(statuses, ", "))
}
