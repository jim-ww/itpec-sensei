package core

import (
	"context"
	"slices"
	"sort"
	"time"

	"github.com/jim-ww/itpec-sensei/examdata"
)

// Calibration thresholds for generated batches.
const (
	CalibrationMinAnswered = 10   // answered questions a batch needs before it is flagged
	CalibrationMargin      = 0.20 // actual − expected accuracy beyond this flags a batch
)

// Batch calibration flags.
const (
	FlagTooEasy = "too easy"
	FlagTooHard = "too hard"
)

// arithStatTags are the tags the generated summary breaks accuracy and
// timing down by (see subjectb's arithmetic-load tags), plus math-knowledge.
var arithStatTags = []string{"arith-none", "arith-light", "arith-heavy", "skip-candidate", "math-knowledge"}

// GeneratedSummary is the "Generated Subject B" section: generated
// attempts only, never mixed with real ones. Assisted attempts (answered
// after running an option) and reported questions stay out of every
// number except Assisted.
type GeneratedSummary struct {
	Answered     int         `json:"answered"`
	Correct      int         `json:"correct"`
	Accuracy     float64     `json:"accuracy"`
	Assisted     int         `json:"assisted"`
	Reported     int         `json:"reported"`
	ReviewQueue  int         `json:"reviewQueue"`
	AvgTimeMs    float64     `json:"avgTimeMs,omitempty"` // timed sessions only, like PartStat
	MedianTimeMs float64     `json:"medianTimeMs,omitempty"`
	Topics       []TopicStat `json:"topics"`
	Batches      []BatchStat `json:"batches"`
	Arith        []ArithStat `json:"arith"`
	// Kinds splits accuracy by question kind: code (Q1–Q16) and security
	// (Q17–Q20, reviewed but not machine-verified); Tag is the kind.
	Kinds []ArithStat `json:"kinds"`
}

// BatchStat is one generated batch's coverage, accuracy and calibration.
type BatchStat struct {
	ExamID         string  `json:"examId"`
	Answered       int     `json:"answered"`
	Correct        int     `json:"correct"`
	Accuracy       float64 `json:"accuracy"`
	QuestionsSeen  int     `json:"questionsSeen"`
	TotalQuestions int     `json:"totalQuestions"`
	Coverage       float64 `json:"coverage"`
	// Expected is the mean of your real FE-B accuracy in each answered
	// question's topic; ExpectedN is how many answers it is based on.
	Expected  float64 `json:"expected"`
	ExpectedN int     `json:"expectedN"`
	Flag      string  `json:"flag,omitempty"` // FlagTooEasy, FlagTooHard or ""
}

// ArithStat is accuracy and timing for one arithmetic-load tag.
type ArithStat struct {
	Tag       string  `json:"tag"`
	Answered  int     `json:"answered"`
	Correct   int     `json:"correct"`
	Accuracy  float64 `json:"accuracy"`
	AvgTimeMs float64 `json:"avgTimeMs,omitempty"`
}

// GetGeneratedSummary computes the generated section for period.
func (c *Core) GetGeneratedSummary(ctx context.Context, period Period) (*GeneratedSummary, error) {
	rows, err := c.Repo.ListAttempts(ctx, AttemptFilter{Since: periodSince(period)}, "", 0)
	if err != nil {
		return nil, err
	}
	rows = keepSource(rows, SourceGenerated)
	reported, err := c.Repo.ReportedQuestions(ctx)
	if err != nil {
		return nil, err
	}
	timed, err := c.timedSessionIDs(ctx)
	if err != nil {
		return nil, err
	}
	realTopics, err := c.GetTopicStats(ctx, ScopeFilter{Part: "pm", Source: SourceReal})
	if err != nil {
		return nil, err
	}
	realAcc := map[string]float64{}
	for _, s := range realTopics {
		if s.Answered > 0 {
			realAcc[s.Topic] = s.Accuracy
		}
	}

	s := &GeneratedSummary{Reported: len(reported)}
	type acc struct {
		answered, correct int
		times             []int
	}
	byTopic := map[string]*acc{}
	byTag := map[string]*acc{}
	byKind := map[string]*acc{}
	type batchAcc struct {
		acc
		seen          map[string]bool
		expected      float64
		expectedCount int
	}
	byBatch := map[string]*batchAcc{}
	getBatch := func(id string) *batchAcc {
		b := byBatch[id]
		if b == nil {
			b = &batchAcc{seen: map[string]bool{}}
			byBatch[id] = b
		}
		return b
	}
	for _, id := range c.Bank.Exams() {
		if IsGenerated(id) {
			getBatch(id)
		}
	}
	var times []int
	for _, a := range rows {
		if _, bad := reported[a.QuestionID]; bad {
			continue
		}
		if a.Assisted {
			s.Assisted++
			continue
		}
		q := c.Bank.Question(a.QuestionID)
		if q == nil {
			continue
		}
		s.Answered++
		if a.Correct {
			s.Correct++
		}
		if a.TimeTakenMs > 0 && timed[a.SessionID] {
			times = append(times, a.TimeTakenMs)
		}
		add := func(m map[string]*acc, key string) {
			x := m[key]
			if x == nil {
				x = &acc{}
				m[key] = x
			}
			x.answered++
			if a.Correct {
				x.correct++
			}
			if a.TimeTakenMs > 0 {
				x.times = append(x.times, a.TimeTakenMs)
			}
		}
		add(byTopic, q.Topic())
		if q.Text != nil {
			add(byKind, q.Text.Kind)
		}
		for _, tag := range q.Tags {
			if slices.Contains(arithStatTags, tag) {
				add(byTag, tag)
			}
		}
		b := getBatch(q.ExamID)
		b.answered++
		if a.Correct {
			b.correct++
		}
		b.seen[a.QuestionID] = true
		if r, ok := realAcc[q.Topic()]; ok {
			b.expected += r
			b.expectedCount++
		}
	}
	s.Accuracy = ratio(s.Correct, s.Answered)
	s.AvgTimeMs, s.MedianTimeMs = timeStats(times)

	for topic, a := range byTopic {
		s.Topics = append(s.Topics, TopicStat{Topic: topic, Answered: a.answered, Correct: a.correct, Accuracy: ratio(a.correct, a.answered)})
	}
	sort.Slice(s.Topics, func(i, j int) bool { return s.Topics[i].Topic < s.Topics[j].Topic })
	for _, tag := range arithStatTags {
		if a := byTag[tag]; a != nil {
			avg, _ := timeStats(a.times)
			s.Arith = append(s.Arith, ArithStat{Tag: tag, Answered: a.answered, Correct: a.correct, Accuracy: ratio(a.correct, a.answered), AvgTimeMs: avg})
		}
	}
	for _, kind := range []string{examdata.KindCode, examdata.KindSecurity} {
		if a := byKind[kind]; a != nil {
			avg, _ := timeStats(a.times)
			s.Kinds = append(s.Kinds, ArithStat{Tag: kind, Answered: a.answered, Correct: a.correct, Accuracy: ratio(a.correct, a.answered), AvgTimeMs: avg})
		}
	}
	for id, b := range byBatch {
		bs := BatchStat{
			ExamID: id, Answered: b.answered, Correct: b.correct, Accuracy: ratio(b.correct, b.answered),
			QuestionsSeen: len(b.seen), TotalQuestions: c.Bank.ExamQuestionCount(id), ExpectedN: b.expectedCount,
		}
		bs.Coverage = ratio(bs.QuestionsSeen, bs.TotalQuestions)
		if b.expectedCount > 0 {
			bs.Expected = b.expected / float64(b.expectedCount)
		}
		bs.Flag = calibrationFlag(bs)
		s.Batches = append(s.Batches, bs)
	}
	sort.Slice(s.Batches, func(i, j int) bool { return s.Batches[i].ExamID < s.Batches[j].ExamID })

	due, err := c.Repo.DueQuestionIDs(ctx, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	for id := range due {
		if _, bad := reported[id]; IsGenerated(id) && !bad {
			s.ReviewQueue++
		}
	}
	return s, nil
}

// calibrationFlag compares a batch's accuracy with the accuracy your real
// FE-B answers predict for its topics.
func calibrationFlag(b BatchStat) string {
	if b.Answered < CalibrationMinAnswered || b.ExpectedN < CalibrationMinAnswered {
		return ""
	}
	switch diff := b.Accuracy - b.Expected; {
	case diff > CalibrationMargin:
		return FlagTooEasy
	case diff < -CalibrationMargin:
		return FlagTooHard
	}
	return ""
}

func ratio(n, d int) float64 {
	if d == 0 {
		return 0
	}
	return float64(n) / float64(d)
}
