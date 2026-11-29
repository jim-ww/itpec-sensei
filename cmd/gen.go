package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jim-ww/itpec-sensei/examdata"
	"github.com/jim-ww/itpec-sensei/subjectb"
)

// newGenCmd implements `itpec-sensei gen …`: the pipeline for generated
// Subject B batches (see docs/generated-subject-b.md). It needs no
// question bank, only the data dir.
func newGenCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "gen",
		Short: "Check, import and list generated Subject B question batches",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return app.resolveDataDir()
		},
	}
	cmd.AddCommand(newGenCheckCmd(app))
	return cmd
}

func newGenCheckCmd(app *App) *cobra.Command {
	var verbose bool
	cmd := &cobra.Command{
		Use:   "check <batch.json>",
		Short: "Verify a batch: run every option of every question against its reference",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := readBatch(args[0])
			if err != nil {
				return err
			}
			if ok := printCheck(d, verbose); !ok {
				return fmt.Errorf("%s: check failed", args[0])
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "also show the per-option report of questions that pass")
	return cmd
}

func readBatch(path string) (*examdata.ExamData, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var d examdata.ExamData
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for i := range d.Questions {
		d.Questions[i].ExamID = d.ExamID
		d.Questions[i].DecodeAnswer()
	}
	return &d, nil
}

// printCheck checks d, prints the result and reports whether everything
// passed.
func printCheck(d *examdata.ExamData, verbose bool) bool {
	batchErrs, reports := subjectb.CheckBatch(d)
	ok := len(batchErrs) == 0
	for _, e := range batchErrs {
		fmt.Printf("batch: %s\n", e)
	}
	passed := 0
	for _, r := range reports {
		if r.OK() {
			passed++
		} else {
			ok = false
		}
		if !r.OK() || verbose {
			fmt.Print(r.Describe())
		} else {
			fmt.Printf("q%d ok (%s)\n", r.ID, strings.Join(r.Matching, ""))
		}
	}
	fmt.Printf("%s: %d/%d questions pass\n", d.ExamID, passed, len(reports))
	return ok
}
