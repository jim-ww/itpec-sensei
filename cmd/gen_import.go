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
		Use:   "import <batch.json|dir>...",
		Short: "Check batches and copy them into the generated question store",
		Long: `Re-runs gen check, records each question's per-option report and status,
and writes each batch to <data dir>/generated/<examId>.json, where practice
finds it. "itpec-sensei data" never touches that directory.

A directory argument imports every *.json file directly in it. A batch that
fails does not stop the others; the command exits with an error at the end.`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			paths, err := batchPaths(args)
			if err != nil {
				return err
			}
			corpus, err := loadCorpus(app.DataDir)
			if err != nil {
				return err
			}
			var failed []string
			seen := map[string]string{}
			for _, p := range paths {
				if err := importOne(app, corpus, p, replace, seen); err != nil {
					fmt.Fprintf(os.Stderr, "%s: %v\n", p, err)
					failed = append(failed, p)
				}
			}
			if len(failed) > 0 {
				return fmt.Errorf("%d of %d batches not imported: %s", len(failed), len(paths), strings.Join(failed, ", "))
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&replace, "replace", false, "overwrite an already imported batch with the same exam id")
	return cmd
}

// batchPaths expands directory arguments into the *.json files directly in
// them, sorted by name. File arguments are kept as given.
func batchPaths(args []string) ([]string, error) {
	var paths []string
	for _, a := range args {
		info, err := os.Stat(a)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			paths = append(paths, a)
			continue
		}
		matches, err := filepath.Glob(filepath.Join(a, "*.json"))
		if err != nil {
			return nil, err
		}
		var files []string
		for _, m := range matches {
			if fi, err := os.Stat(m); err == nil && !fi.IsDir() {
				files = append(files, m)
			}
		}
		if len(files) == 0 {
			return nil, fmt.Errorf("%s: no .json files", a)
		}
		sort.Strings(files)
		paths = append(paths, files...)
	}
	return paths, nil
}

// importOne imports the batch at path. seen maps exam ids already imported in
// this run to their file, so two files with one exam id don't overwrite each other.
func importOne(app *App, corpus *subjectb.Corpus, path string, replace bool, seen map[string]string) error {
	d, err := readBatch(path)
	if err != nil {
		return err
	}
	if prev, ok := seen[d.ExamID]; ok {
		return fmt.Errorf("%s is also in %s", d.ExamID, prev)
	}
	dest := filepath.Join(generatedDir(app.DataDir), d.ExamID+".json")
	if _, err := os.Stat(dest); err == nil && !replace {
		return fmt.Errorf("%s is already imported; pass --replace to overwrite it (question ids and answer history stay)", d.ExamID)
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := importBatch(d, corpus, dest); err != nil {
		return err
	}
	seen[d.ExamID] = path
	fmt.Printf("Imported %s (%d questions) to %s\n", d.ExamID, len(d.Questions), dest)
	fmt.Printf("Practice it: itpec-sensei practice --exam %s --order sequential --time-limit %dm\n", d.ExamID, d.ExamInfo.DurationMinutes)
	return nil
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
