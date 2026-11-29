package core

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrInvalidAnswer marks a SubmitAnswer error caused by malformed input
// (characters other than a-z/',') rather than a real failure to record the
// attempt — callers should re-prompt for the same question instead of
// advancing.
var ErrInvalidAnswer = errors.New("invalid answer characters")

// SubmitAnswer grades answer against the embedded correct answer for questionID
// (a Question.GlobalID(), as returned by GetNextQuestion), records the attempt,
// and returns correctness + explanation.
func (c *Core) SubmitAnswer(ctx context.Context, sessionID int64, questionID string, answer string, timedOut bool, timeTakenMs int) (*AnswerResult, error) {
	return c.SubmitAnswerAssisted(ctx, sessionID, questionID, answer, timedOut, timeTakenMs, false)
}

// SubmitAnswerAssisted is SubmitAnswer for an answer that may have been
// given after running options against the stem's examples (generated
// questions). An assisted attempt is recorded but never scheduled for
// review.
func (c *Core) SubmitAnswerAssisted(ctx context.Context, sessionID int64, questionID string, answer string, timedOut bool, timeTakenMs int, assisted bool) (*AnswerResult, error) {
	q := c.Bank.Question(questionID)
	if q == nil {
		return nil, fmt.Errorf("unknown question id %q", questionID)
	}

	answer = normalizeIdk(answer)
	if answer != "idk" && !validAnswerChars(answer) {
		return nil, fmt.Errorf("%w: answer %q contains characters other than a-z and ',' — ask the user again for their answer letter(s)", ErrInvalidAnswer, answer)
	}
	score, correct := gradeAnswer(q, answer)

	now := time.Now().UTC()
	if err := c.Repo.InsertAttempt(ctx, sessionID, questionID, answer, correct, score, timedOut, timeTakenMs, assisted, now); err != nil {
		return nil, fmt.Errorf("record attempt: %w", err)
	}
	if assisted {
		return &AnswerResult{Correct: correct, Score: score, CorrectAnswer: AnswerLabel(q), Explanation: q.Explanation}, nil
	}
	if err := c.updateSRS(ctx, questionID, correct, now); err != nil {
		return nil, fmt.Errorf("update srs: %w", err)
	}

	return &AnswerResult{Correct: correct, Score: score, CorrectAnswer: AnswerLabel(q), Explanation: q.Explanation}, nil
}

// AnswerLabel returns the correct answer, formatted for display: a bare
// letter for a simple question, or "sq[bq]=answer" pairs space-separated, in
// submission order, for a multi-part (Part B) question — the same order
// gradeAnswer expects a comma-separated multi-part answer's parts in.
func AnswerLabel(q *Question) string {
	if q.SimpleAnswer != "" {
		return q.SimpleAnswer
	}
	if len(q.SubAnswers) == 0 {
		return ""
	}
	parts := make([]string, len(q.SubAnswers))
	for i, sa := range q.SubAnswers {
		if sa.BQ != "" {
			parts[i] = fmt.Sprintf("%d%s=%s", sa.SQ, sa.BQ, sa.Answer)
		} else {
			parts[i] = fmt.Sprintf("%d=%s", sa.SQ, sa.Answer)
		}
	}
	return strings.Join(parts, " ")
}

// UndoLastAnswer deletes the most recently recorded attempt and returns what
// it deleted, so a mis-stated or accidentally submitted answer can be
// retracted. If sessionID is nonzero, only that session's attempts are
// considered; otherwise the single most recent attempt across all sessions
// is undone.
func (c *Core) UndoLastAnswer(ctx context.Context, sessionID int64) (*AttemptRecord, error) {
	rows, err := c.Repo.ListAttempts(ctx, AttemptFilter{SessionID: sessionID}, HistoryNewestFirst, 1)
	if err != nil {
		return nil, fmt.Errorf("find last attempt: %w", err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("no attempts to undo")
	}
	last := rows[0]

	r := &AttemptRecord{
		QuestionID:  last.QuestionID,
		Answer:      last.Answer,
		Correct:     last.Correct,
		Score:       last.Score,
		TimedOut:    last.TimedOut,
		TimeTakenMs: last.TimeTakenMs,
		AnsweredAt:  last.AnsweredAt,
	}
	if q := c.Bank.Question(r.QuestionID); q != nil {
		r.ExamID = q.ExamID
		r.Topic = q.Topic()
	}

	if err := c.Repo.DeleteAttempt(ctx, last.ID); err != nil {
		return nil, err
	}
	return r, nil
}

// normalizeIdk maps the two "I don't know" sentinels callers are asked to
// send — "?" (CLI keypress) and "idk" (both CLI and, per the MCP tool's
// documented contract, what the AI must pass when the user doesn't know,
// rather than relaying the user's raw wording, which is too open-ended to
// pattern-match reliably) — onto a single canonical value, so it's recorded
// consistently in the attempts log (distinguishable from a wrong guess) and
// always grades as incorrect.
func normalizeIdk(answer string) string {
	if answer == "?" || strings.EqualFold(answer, "idk") {
		return "idk"
	}
	return answer
}

// validAnswerChars reports whether answer contains only letters and commas,
// the only characters a well-formed answer (single letter, or comma-separated
// letters for a multi-part question) can contain.
func validAnswerChars(answer string) bool {
	for _, r := range answer {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && r != ',' {
			return false
		}
	}
	return answer != ""
}

// gradeAnswer grades answer against q's embedded correct answer, returning
// the fraction of blanks answered correctly (score) and whether every blank
// was correct (correct == (score == 1.0)). Simple questions submit a single
// letter. Multi-part (Part B sq/bq) questions submit a comma-separated list
// of one letter per sub-answer, in the same order as q.SubAnswers (see
// AnswerLabel) — each blank is graded independently and contributes its own
// fraction of the score, matching how ITPEC/IPA allocate points per blank
// rather than all-or-nothing per question.
func gradeAnswer(q *Question, answer string) (score float64, correct bool) {
	answer = strings.TrimSpace(answer)

	if len(q.SubAnswers) == 0 {
		if q.SimpleAnswer == "" {
			return 0, false
		}
		if strings.EqualFold(q.SimpleAnswer, answer) {
			return 1, true
		}
		return 0, false
	}

	parts := strings.Split(answer, ",")
	total := len(q.SubAnswers)
	matched := 0
	for i, sa := range q.SubAnswers {
		if i < len(parts) && strings.EqualFold(sa.Answer, strings.TrimSpace(parts[i])) {
			matched++
		}
	}
	return float64(matched) / float64(total), matched == total
}
