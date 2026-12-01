package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jim-ww/itpec-sensei/core"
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
	cmd.AddCommand(newGenCheckCmd(app), newGenImportCmd(app), newGenListCmd(app), newGenPromptCmd(app), newGenShowCmd(app), newGenReviewCmd(app), newGenMergeCmd(app))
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
			corpus, err := loadCorpus(app.DataDir)
			if err != nil {
				return err
			}
			if ok := printCheck(d, corpus, verbose); !ok {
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
func printCheck(d *examdata.ExamData, corpus *subjectb.Corpus, verbose bool) bool {
	batchErrs, reports := checkBatch(d, corpus)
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
			if len(r.Matching) == 0 {
				fmt.Printf("q%d ok (not machine-verified, needs review)\n", r.ID)
			} else {
				fmt.Printf("q%d ok (%s)\n", r.ID, strings.Join(r.Matching, ""))
			}
			for _, w := range r.Warnings {
				fmt.Printf("  warning: %s\n", w)
			}
		}
	}
	fmt.Printf("%s: %d/%d questions pass\n", d.ExamID, passed, len(reports))
	return ok
}

// checkBatch runs the checker and the dedup rules on d.
func checkBatch(d *examdata.ExamData, corpus *subjectb.Corpus) ([]string, []subjectb.Report) {
	batchErrs, reports := subjectb.CheckBatch(d)
	errs, warns := corpus.Dedup(d)
	for i := range reports {
		id := reports[i].ID
		reports[i].Errors = append(reports[i].Errors, errs[id]...)
		reports[i].Warnings = append(reports[i].Warnings, warns[id]...)
	}
	return batchErrs, reports
}

// generatedDir is where imported batches live.
func generatedDir(dataDir string) string {
	return filepath.Join(dataDir, core.GeneratedDirName)
}

// loadImported reads every imported batch.
func loadImported(dataDir string) ([]*examdata.ExamData, error) {
	files, err := filepath.Glob(filepath.Join(generatedDir(dataDir), "GEN-*.json"))
	if err != nil {
		return nil, err
	}
	var out []*examdata.ExamData
	for _, f := range files {
		d, err := readBatch(f)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func loadCorpus(dataDir string) (*subjectb.Corpus, error) {
	imported, err := loadImported(dataDir)
	if err != nil {
		return nil, err
	}
	return subjectb.NewCorpus(imported)
}
