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

// WithoutReported drops reported questions from pool.
func (c *Core) WithoutReported(ctx context.Context, pool []*Question) ([]*Question, error) {
	reported, err := c.Repo.ReportedQuestions(ctx)
	if err != nil {
		return nil, err
	}
	if len(reported) == 0 {
		return pool, nil
	}
	var out []*Question
	for _, q := range pool {
		if _, bad := reported[q.GlobalID()]; !bad {
			out = append(out, q)
		}
	}
	return out, nil
}
