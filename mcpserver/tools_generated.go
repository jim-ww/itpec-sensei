package mcpserver

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/jim-ww/itpec-sensei/core"
	"github.com/jim-ww/itpec-sensei/examdata"
	"github.com/jim-ww/itpec-sensei/subjectb"
	"github.com/jim-ww/itpec-sensei/termui"
)

// registerGeneratedTools registers preview_option and report_question,
// which only apply to generated (text) questions.
func (t *toolCtx) registerGeneratedTools(server *mcp.Server) {
	c, sess := t.c, t.sess

	mcp.AddTool(server, &mcp.Tool{
		Name:        "preview_option",
		Description: "For a generated (text) question: show the program with one option filled in, before the user answers, when the user asks to see it. With run=true, also run the stem's example calls with that option; this usually reveals the answer, so only do it when the user asks, and their next answer to this question is recorded as assisted (not counted in accuracy).",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in previewOptionIn) (*mcp.CallToolResult, previewOptionOut, error) {
		q := c.Bank.Question(in.QuestionID)
		if q == nil || q.Text == nil {
			return nil, previewOptionOut{}, fmt.Errorf("%q is not a generated question", in.QuestionID)
		}
		o := q.Text.Option(in.Option)
		if o == nil {
			return nil, previewOptionOut{}, fmt.Errorf("question %s has no option %q", in.QuestionID, in.Option)
		}
		program := q.Text.Program()
		if program == "" {
			return nil, previewOptionOut{}, fmt.Errorf("question %s has no program", in.QuestionID)
		}
		filled, spans, err := subjectb.Fill(program, o.Fill)
		if err != nil {
			return nil, previewOptionOut{}, err
		}
		out := previewOptionOut{Program: termui.RenderProgram(filled, spans, len(q.Text.Blanks) == 1, termui.QuestionStyle{})}
		if in.Run {
			previews, err := subjectb.PreviewOption(q.Text, in.Option, nil, false)
			if err != nil {
				return nil, previewOptionOut{}, err
			}
			for _, p := range previews {
				out.Results = append(out.Results, p.String())
			}
			if sess.assisted == nil {
				sess.assisted = map[string]bool{}
			}
			sess.assisted[in.QuestionID] = true
			out.Assisted = true
		}
		return nil, out, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "report_question",
		Description: "Report a generated question as broken (wrong answer, ambiguous, two correct options) when the user says so. It is left out of selection and of the generated stats from then on.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in reportQuestionIn) (*mcp.CallToolResult, reportQuestionOut, error) {
		if err := c.ReportQuestion(ctx, in.QuestionID, in.Reason); err != nil {
			return nil, reportQuestionOut{}, err
		}
		return nil, reportQuestionOut{Reported: true}, nil
	})
}

func optionReportFor(q *core.Question) []optionReportOut {
	if q == nil || q.Text == nil {
		return nil
	}
	var out []optionReportOut
	if q.Text.Kind == examdata.KindSecurity {
		for _, o := range q.Text.Options {
			if o.Rationale != "" {
				out = append(out, optionReportOut{Label: o.Label, Reason: o.Rationale})
			}
		}
		return out
	}
	for _, r := range q.Text.Report {
		if !r.Matches {
			out = append(out, optionReportOut{Label: r.Label, Reason: r.Reason})
		}
	}
	return out
}

func generatedExams(c *core.Core) []generatedExamOut {
	var out []generatedExamOut
	for _, id := range c.Bank.Exams() {
		if !core.IsGenerated(id) {
			continue
		}
		g := generatedExamOut{ExamID: id, Status: map[string]int{}}
		for _, q := range c.Bank.Questions("", id) {
			g.Questions++
			if q.Text != nil {
				g.Status[q.Text.Status]++
			}
		}
		out = append(out, g)
	}
	return out
}

// sourceIn validates a tool's source input; "" stays "" (real, or
// generated for a GEN- exam).
func sourceIn(s string) (string, error) {
	if s == "" {
		return "", nil
	}
	return core.ParseSource(s)
}
