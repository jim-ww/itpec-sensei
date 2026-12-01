package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/jim-ww/itpec-sensei/core"
	"github.com/jim-ww/itpec-sensei/examdata"
	"github.com/jim-ww/itpec-sensei/subjectb"
)

func newGenPromptCmd(app *App) *cobra.Command {
	var batch, out, phase string
	var slots []int
	cmd := &cobra.Command{
		Use:   "prompt",
		Short: "Print the generation prompt for the next batch, or for its security questions",
		Long: `Prints the style brief, the slot plan, the batch schema, real exemplars,
the supported pseudocode notation and a do-not-repeat list, for a Claude
Opus session to write a batch from. See the generate-subject-b skill.`,
		Args: cobra.NoArgs,
		Example: `  itpec-sensei gen prompt
  itpec-sensei gen prompt --batch GEN-0002_FE-B --slots 3,7
  itpec-sensei gen prompt --phase security --batch GEN-0002_FE-B`,
		RunE: func(cmd *cobra.Command, args []string) error {
			security := phase == "security"
			if !security && phase != "code" {
				return fmt.Errorf("--phase %s: expected code or security", phase)
			}
			imported, err := loadImported(app.DataDir)
			if err != nil {
				return err
			}
			if batch == "" {
				batch = nextBatchID(imported)
			}
			n, err := batchNumber(batch)
			if err != nil {
				return err
			}
			plan := subjectb.PlanBatch(n)
			if security {
				plan = subjectb.PlanSecurity(n)
			}
			if len(slots) > 0 {
				var picked []subjectb.Slot
				for _, s := range plan {
					for _, id := range slots {
						if s.ID == id {
							picked = append(picked, s)
						}
					}
				}
				plan = picked
			}
			avoid, err := avoidList(app.DataDir, imported, batch, security)
			if err != nil {
				return err
			}
			if out == "" {
				out = batch + ".json"
				if security {
					out = batch + ".security.json"
				}
			}
			if security {
				fmt.Print(subjectb.SecurityBrief(subjectb.BriefInput{
					ExamID:    batch,
					CreatedAt: time.Now().Format("2006-01-02"),
					Slots:     plan,
					Avoid:     avoid,
					Path:      out,
				}))
				return nil
			}
			summary, err := generatedSummary(cmd.Context(), app)
			if err != nil {
				return err
			}
			fmt.Print(subjectb.Brief(subjectb.BriefInput{
				ExamID:    batch,
				CreatedAt: time.Now().Format("2006-01-02"),
				Slots:     plan,
				Avoid:     avoid,
				Hint:      calibrationHint(summary),
				Path:      out,
			}))
			return nil
		},
	}
	cmd.Flags().StringVar(&batch, "batch", "", "batch id, e.g. GEN-0002_FE-B (default: the next unused number)")
	cmd.Flags().IntSliceVar(&slots, "slots", nil, "only these question slots, e.g. 3,7 (to regenerate failing questions)")
	cmd.Flags().StringVar(&out, "out", "", "file the generator should write (default <batch>.json)")
	cmd.Flags().StringVar(&phase, "phase", "code", "code (Q1–Q16) or security (Q17–Q20, merged into the batch with gen merge)")
	return cmd
}

var batchIDRe = regexp.MustCompile(`^GEN-(\d{4})_FE-B$`)

func batchNumber(id string) (int, error) {
	m := batchIDRe.FindStringSubmatch(id)
	if m == nil {
		return 0, fmt.Errorf("batch id %q must look like GEN-0001_FE-B", id)
	}
	return strconv.Atoi(m[1])
}

func nextBatchID(imported []*examdata.ExamData) string {
	highest := 0
	for _, d := range imported {
		if n, err := batchNumber(d.ExamID); err == nil && n > highest {
			highest = n
		}
	}
	return fmt.Sprintf("GEN-%04d_FE-B", highest+1)
}

// avoidList describes every real FE-B question and every imported
// generated question of one kind (code, or security) in one line each, so
// the generator can steer clear.
func avoidList(dataDir string, imported []*examdata.ExamData, batch string, security bool) ([]string, error) {
	var lines []string
	questions := filepath.Join(dataDir, "questions")
	if _, err := os.Stat(questions); err == nil {
		bank, err := core.LoadBank(questions)
		if err != nil {
			return nil, err
		}
		for _, id := range bank.Exams() {
			if !strings.HasSuffix(id, "_FE-B") || core.IsGenerated(id) {
				continue
			}
			for _, q := range bank.Questions("", id) {
				if (q.ID > 16) == security {
					lines = append(lines, avoidLine(q))
				}
			}
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	for _, d := range imported {
		if d.ExamID == batch {
			continue
		}
		for i := range d.Questions {
			q := &d.Questions[i]
			if q.Text != nil && (q.Text.Kind == examdata.KindSecurity) == security {
				lines = append(lines, avoidLine(q))
			}
		}
	}
	return lines, nil
}

var funcNameRe = regexp.MustCompile(`○\s*(?:[A-Za-z]+(?:\s*\[\])?(?:\s+array)?\s*:\s*)?([A-Za-z_]\w*)\s*\(`)

func avoidLine(q *core.Question) string {
	line := fmt.Sprintf("%s q%d %s [%s]", q.ExamID, q.ID, q.Topic(), strings.Join(q.Tags, ", "))
	if q.Text != nil {
		var names []string
		for _, m := range funcNameRe.FindAllStringSubmatch(q.Text.Program(), -1) {
			names = append(names, m[1])
		}
		if len(names) > 0 {
			line += " functions " + strings.Join(names, ", ")
		}
	}
	if q.Explanation != nil {
		summary := strings.Join(strings.Fields(q.Explanation.Explanation), " ")
		if i := strings.Index(summary, ". "); i > 0 {
			summary = summary[:i+1]
		}
		if r := []rune(summary); len(r) > 160 {
			summary = string(r[:160]) + "…"
		}
		if summary != "" {
			line += ": " + summary
		}
	}
	return line
}
