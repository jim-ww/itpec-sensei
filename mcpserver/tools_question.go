package mcpserver

import (
	"cmp"
	"context"
	"fmt"
	"image/png"
	"os"
	"os/exec"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/jim-ww/itpec-sensei/core"
)

// registerQuestionTools registers list_topics, get_next_question,
// get_question, and open_question_image.
func (t *toolCtx) registerQuestionTools(server *mcp.Server) {
	c, sess := t.c, t.sess

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_topics",
		Description: "List available topics (grouped by AM/PM exam session, since AM and PM topics are unrelated) and exam IDs, so the AI can offer filtering rather than guessing.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct{}) (*mcp.CallToolResult, listTopicsOut, error) {
		am, pm, other, err := c.ListTopicsByPart(ctx)
		if err != nil {
			return nil, listTopicsOut{}, err
		}
		exams, err := c.ListExams(ctx)
		if err != nil {
			return nil, listTopicsOut{}, err
		}
		var realExams []string
		for _, id := range exams {
			if !core.IsGenerated(id) {
				realExams = append(realExams, id)
			}
		}
		return nil, listTopicsOut{TopicsAM: am, TopicsPM: pm, TopicsOther: other, Exams: realExams, GeneratedExams: generatedExams(c)}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_tags",
		Description: "List all known fine-grained question tags, so the AI can offer tag filtering on get_next_question rather than guessing tag names.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in struct{}) (*mcp.CallToolResult, listTagsOut, error) {
		return nil, listTagsOut{Tags: c.Bank.Tags()}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_next_question",
		Description: "Return the next practice question, filtered by topic/exam/mode. Generated questions (source=generated, or an examId starting with GEN-) are text questions: format is \"text\", the whole question is in the text field (relay it verbatim), and there is no image. For all others: The question text, diagrams, and answer choices are ONLY in the image at imageUrl — nothing here contains the question itself. You must fetch/view that image yourself to know what's actually being asked before answering or discussing it. When you relay the question to the user, transcribe it as-is — don't reword, summarize, or paraphrase it unless the user explicitly asks you to. If the question has visuals that can't be reliably described in text, call open_question_image to show it to the user directly. Never includes the answer. The tool result also embeds the image directly (always in original/light colors, regardless of imageUrl's dark default) as a fallback for clients that can't fetch imageUrl.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in getNextQuestionIn) (*mcp.CallToolResult, getNextQuestionOut, error) {
		if in.ContinueSessionID != 0 && in.RepeatSessionID != 0 {
			return nil, getNextQuestionOut{}, fmt.Errorf("continueSessionId and repeatSessionId are mutually exclusive")
		}
		topic, examID, tags, unanswered := in.Topic, in.ExamID, in.Tags, in.Unanswered
		source, err := core.ParseSource(in.Source)
		if err != nil {
			return nil, getNextQuestionOut{}, err
		}
		if in.Source == "" {
			source = ""
		}
		if !sess.started {
			switch {
			case in.ContinueSessionID != 0:
				incomplete, err := c.IncompleteSessions(ctx, 0)
				if err != nil {
					return nil, getNextQuestionOut{}, err
				}
				found := false
				for _, s := range incomplete {
					if s.ID == in.ContinueSessionID {
						found = true
						break
					}
				}
				if !found {
					return nil, getNextQuestionOut{}, fmt.Errorf("session %d is not resumable (already completed, or doesn't exist)", in.ContinueSessionID)
				}
				params, err := c.GetSessionParams(ctx, in.ContinueSessionID)
				if err != nil {
					return nil, getNextQuestionOut{}, err
				}
				if topic == "" {
					topic = params.Topic
				}
				if examID == "" {
					examID = params.ExamID
				}
				if len(tags) == 0 {
					tags = params.Tags
				}
				if !unanswered {
					unanswered = params.Unanswered
				}
				if source == "" {
					source = params.Source
				}
				sess.id = in.ContinueSessionID
				sess.source = source
				sess.started = true
			case in.RepeatSessionID != 0:
				params, err := c.GetSessionParams(ctx, in.RepeatSessionID)
				if err != nil {
					return nil, getNextQuestionOut{}, err
				}
				if topic == "" {
					topic = params.Topic
				}
				if examID == "" {
					examID = params.ExamID
				}
				if len(tags) == 0 {
					tags = params.Tags
				}
				if !unanswered {
					unanswered = params.Unanswered
				}
				id, err := c.StartSession(ctx, core.SessionParams{
					ExamType: "fe", ExamID: examID, Topic: topic, Tags: tags,
					Mode: cmp.Or(in.Mode, params.Mode), OrderStrategy: "random", Unanswered: unanswered,
					Source: core.ScopeFilter{ExamID: examID, Source: cmp.Or(source, params.Source)}.EffectiveSource(),
				})
				if err != nil {
					return nil, getNextQuestionOut{}, err
				}
				sess.id = id
				sess.started = true
				sess.source = core.ScopeFilter{ExamID: examID, Source: cmp.Or(source, params.Source)}.EffectiveSource()
			default:
				id, err := c.StartSession(ctx, core.SessionParams{
					ExamType: "fe", ExamID: examID, Topic: topic, Tags: tags,
					Mode: cmp.Or(in.Mode, "normal"), OrderStrategy: "random", Unanswered: unanswered,
					Source: core.ScopeFilter{ExamID: examID, Source: source}.EffectiveSource(),
				})
				if err != nil {
					return nil, getNextQuestionOut{}, err
				}
				sess.id = id
				sess.started = true
				sess.source = core.ScopeFilter{ExamID: examID, Source: source}.EffectiveSource()
			}
		}
		if source == "" && !core.IsGenerated(examID) {
			source = sess.source
		}
		mode := cmp.Or(in.Mode, "random")
		var excludeIDs []string
		if strings.EqualFold(mode, "sequential") {
			answered, err := c.AnsweredQuestionIDs(ctx, sess.id)
			if err != nil {
				return nil, getNextQuestionOut{}, err
			}
			for id := range answered {
				excludeIDs = append(excludeIDs, id)
			}
		}
		q, err := c.GetNextQuestion(ctx, core.QuestionFilter{Topic: topic, ExamID: examID, Tags: tags, Mode: mode, ExcludeIDs: excludeIDs, Unanswered: unanswered, Source: source})
		if err != nil {
			return nil, getNextQuestionOut{}, err
		}
		out := getNextQuestionOut{
			SessionID: sess.id, QuestionID: q.GlobalID(), ExamID: q.ExamID, Number: q.ID,
			SubParts: subAnswerKeysFor(q.SubAnswers),
		}
		if q.Text != nil {
			out.textPayload = textPayloadFor(q)
			summary := fmt.Sprintf("sessionId=%d questionId=%s examId=%s number=%d format=text", out.SessionID, out.QuestionID, out.ExamID, out.Number)
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: summary}, &mcp.TextContent{Text: out.Text}}}, out, nil
		}
		out.ImageURL, out.ImageMode = t.imageURLFor(q, in.LightMode), t.imageModeFor(in.LightMode)
		imgContent, err := t.embedImageFor(q)
		if err != nil {
			return nil, getNextQuestionOut{}, err
		}
		// structuredContent isn't reliably surfaced to the model by every MCP
		// client, so also spell out sessionId/questionId as plain text —
		// submit_answer needs both verbatim and they must not get lost.
		summary := fmt.Sprintf("sessionId=%d questionId=%s examId=%s number=%d imageMode=%s",
			out.SessionID, out.QuestionID, out.ExamID, out.Number, out.ImageMode)
		result := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: summary}, imgContent}}
		return result, out, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_question",
		Description: "Look up one specific question by exam id + question number, e.g. question 34 of 2025A_FE-A — the same examId+number get_next_question returns, so you can look a question back up later (re-fetch, toggle lightMode, or reveal the answer). For a generated (GEN-) exam the question is text only (format \"text\"; relay the text field verbatim, no image). Otherwise: The question text, diagrams, and answer choices are ONLY in the image at imageUrl — nothing here contains the question itself; fetch/view that image yourself before answering or discussing it. When you relay the question to the user, transcribe it as-is — don't reword, summarize, or paraphrase it unless the user explicitly asks you to. If the question has visuals that can't be reliably described in text, call open_question_image to show it to the user directly. Set revealAnswer=true to also return the correct answer (no canned explanation text — explain it yourself) — in which case the question isn't submittable, there's no sessionId, since a revealed answer isn't meant to be graded. The tool result also embeds the image directly (always in original/light colors, regardless of imageUrl's dark default) as a fallback for clients that can't fetch imageUrl.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in getQuestionIn) (*mcp.CallToolResult, getQuestionOut, error) {
		q, err := c.GetQuestion(ctx, in.ExamID, in.Number, in.RevealAnswer)
		if err != nil {
			return nil, getQuestionOut{}, err
		}
		out := getQuestionOut{
			QuestionID: q.GlobalID(), ExamID: q.ExamID, Number: q.ID,
			ImageURL: t.imageURLFor(q, in.LightMode), ImageMode: t.imageModeFor(in.LightMode),
		}
		if !in.RevealAnswer {
			if !sess.started {
				id, err := c.StartSession(ctx, core.SessionParams{ExamType: "fe", ExamID: in.ExamID, Mode: "lookup", OrderStrategy: "direct", Source: core.SourceOf(in.ExamID)})
				if err != nil {
					return nil, getQuestionOut{}, err
				}
				sess.id = id
				sess.started = true
			}
			out.SessionID = sess.id
		}
		if q.Explanation != nil {
			out.Topic = q.Explanation.Topic
		}
		out.Tags = q.Tags
		out.Answer = q.Answer
		out.SimpleAnswer = q.SimpleAnswer
		out.SubAnswers = q.SubAnswers
		if !in.RevealAnswer {
			// q's SubAnswers were stripped (with the rest of the answer) by
			// GetQuestion, so the blank structure (without answers) is looked
			// up separately — the AI needs to know how many blanks/labels to
			// collect before it can call submit_answer.
			if full := c.Bank.QuestionByExamAndNumber(in.ExamID, in.Number); full != nil {
				out.SubParts = subAnswerKeysFor(full.SubAnswers)
			}
		}
		if q.Text != nil {
			out.ImageURL, out.ImageMode = "", ""
			out.textPayload = textPayloadFor(q)
			summary := fmt.Sprintf("questionId=%s examId=%s number=%d format=text", out.QuestionID, out.ExamID, out.Number)
			if out.SessionID != 0 {
				summary = fmt.Sprintf("sessionId=%d %s", out.SessionID, summary)
			}
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: summary}, &mcp.TextContent{Text: out.Text}}}, out, nil
		}
		imgContent, err := t.embedImageFor(q)
		if err != nil {
			return nil, getQuestionOut{}, err
		}
		// structuredContent isn't reliably surfaced to the model by every MCP
		// client, so also spell out sessionId/questionId as plain text —
		// submit_answer needs both verbatim and they must not get lost.
		summary := fmt.Sprintf("questionId=%s examId=%s number=%d imageMode=%s", out.QuestionID, out.ExamID, out.Number, out.ImageMode)
		if out.SessionID != 0 {
			summary = fmt.Sprintf("sessionId=%d %s", out.SessionID, summary)
		}
		result := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: summary}, imgContent}}
		return result, out, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "open_question_image",
		Description: "Display this question's image, with its answer options, to the user directly, exactly as it is. Call this when the question has visuals — diagrams, charts, tables, code — that can't be reliably described in text alone.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in openQuestionImageIn) (*mcp.CallToolResult, openQuestionImageOut, error) {
		q := c.Bank.QuestionByExamAndNumber(in.ExamID, in.Number)
		if q == nil {
			return nil, openQuestionImageOut{}, fmt.Errorf("question %s#%d not found", in.ExamID, in.Number)
		}
		img, err := c.Bank.Image(q)
		if err != nil {
			return nil, openQuestionImageOut{}, err
		}
		if !in.LightMode {
			img = core.InvertImage(img)
		}
		tmp, err := os.CreateTemp("", "itpec-sensei-*.png")
		if err != nil {
			return nil, openQuestionImageOut{}, err
		}
		defer tmp.Close()
		if err := png.Encode(tmp, img); err != nil {
			return nil, openQuestionImageOut{}, err
		}

		killPreviousViewer(sess)
		if err := exec.Command(t.imageViewerCmd, tmp.Name()).Start(); err != nil {
			return nil, openQuestionImageOut{}, fmt.Errorf("%s %s: %w", t.imageViewerCmd, tmp.Name(), err)
		}
		sess.lastExternalImage = tmp.Name()

		return nil, openQuestionImageOut{Opened: true, Viewer: t.imageViewerCmd, ImageMode: t.imageModeFor(in.LightMode)}, nil
	})
}
