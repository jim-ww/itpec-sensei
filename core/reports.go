package core

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// ReportQuestion marks a generated (text) question as broken: it is left
// out of selection and of the generated stats from then on.
func (c *Core) ReportQuestion(ctx context.Context, questionID, reason string) error {
	q := c.Bank.Question(questionID)
	if q == nil {
		return fmt.Errorf("unknown question id %q", questionID)
	}
	if q.Text == nil {
		return fmt.Errorf("question %s is a real exam question; only generated questions can be reported", questionID)
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "no reason given"
	}
	return c.Repo.ReportQuestion(ctx, questionID, reason, time.Now().UTC())
}

// ReportedQuestions returns the reason of every reported question by id.
func (c *Core) ReportedQuestions(ctx context.Context) (map[string]string, error) {
	return c.Repo.ReportedQuestions(ctx)
}

// IgnoreQuestion marks a question as never to be asked again. Its
// attempts so far are kept.
func (c *Core) IgnoreQuestion(ctx context.Context, questionID string) error {
	if c.Bank.Question(questionID) == nil {
		return fmt.Errorf("unknown question id %q", questionID)
	}
	return c.Repo.IgnoreQuestion(ctx, questionID, time.Now().UTC())
}

// WithoutExcluded drops reported and ignored questions from pool.
func (c *Core) WithoutExcluded(ctx context.Context, pool []*Question) ([]*Question, error) {
	reported, err := c.Repo.ReportedQuestions(ctx)
	if err != nil {
		return nil, err
	}
	ignored, err := c.Repo.IgnoredQuestions(ctx)
	if err != nil {
		return nil, err
	}
	if len(reported) == 0 && len(ignored) == 0 {
		return pool, nil
	}
	var out []*Question
	for _, q := range pool {
		_, bad := reported[q.GlobalID()]
		if !bad && !ignored[q.GlobalID()] {
			out = append(out, q)
		}
	}
	return out, nil
}
