package subjectb

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/jim-ww/itpec-sensei/examdata"
	"github.com/jim-ww/itpec-sensei/pseudo"
)

// Similarity thresholds (Jaccard index of n-gram sets).
const (
	ProgramSimilarityLimit = 0.6 // token 4-grams; at or above rejects
	StemSimilarityLimit    = 0.7 // word 3-grams; at or above warns
)

// Fingerprint returns the token 4-grams of a program, with identifiers
// renamed by first appearance and string contents dropped, so renaming
// variables or changing messages doesn't hide a copy.
func Fingerprint(src string) map[string]bool {
	names := map[string]string{}
	var toks []string
	for _, t := range pseudo.Tokens(src) {
		switch t.Kind {
		case pseudo.TokenComment:
			continue
		case pseudo.TokenIdent:
			n, ok := names[t.Text]
			if !ok {
				n = fmt.Sprintf("v%d", len(names))
				names[t.Text] = n
			}
			toks = append(toks, n)
		case pseudo.TokenString:
			toks = append(toks, `""`)
		default:
			toks = append(toks, t.Text)
		}
	}
	return ngrams(toks, 4)
}

func stemGrams(t *examdata.Text) map[string]bool {
	return ngrams(strings.Fields(strings.ToLower(stemText(t))), 3)
}

func ngrams(toks []string, n int) map[string]bool {
	set := map[string]bool{}
	for i := 0; i+n <= len(toks); i++ {
		set[strings.Join(toks[i:i+n], " ")] = true
	}
	return set
}

// Jaccard returns |a ∩ b| / |a ∪ b|, 0 for two empty sets.
func Jaccard(a, b map[string]bool) float64 {
	inter := 0
	for k := range a {
		if b[k] {
			inter++
		}
	}
	union := len(a) + len(b) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

// metaTags describe a question's load, not its algorithm.
var metaTags = []string{ArithNone, ArithLight, ArithHeavy, SkipCandidate, ParityCheck, MathKnowledge}

// Algorithm returns the tag naming a question's algorithm: its first tag
// that isn't an arithmetic-load or difficulty tag.
func Algorithm(q *examdata.Question) string {
	for _, t := range q.Tags {
		if !slices.Contains(metaTags, t) {
			return t
		}
	}
	return ""
}

// Corpus is what new questions are compared with.
type Corpus struct {
	programs []corpusProgram
	stems    []corpusProgram
	batches  map[string]*examdata.ExamData
}

type corpusProgram struct {
	name  string
	grams map[string]bool
}

// NewCorpus builds a corpus from the real exam transcriptions and the
// given imported batches.
func NewCorpus(imported []*examdata.ExamData) (*Corpus, error) {
	c := &Corpus{batches: map[string]*examdata.ExamData{}}
	files, err := fs.Glob(pseudo.ExamPrograms, "testdata/20*.pseudo")
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		raw, err := fs.ReadFile(pseudo.ExamPrograms, f)
		if err != nil {
			return nil, err
		}
		c.programs = append(c.programs, corpusProgram{"real " + strings.TrimSuffix(path.Base(f), ".pseudo"), Fingerprint(string(raw))})
	}
	for _, d := range imported {
		c.batches[d.ExamID] = d
		for i := range d.Questions {
			q := &d.Questions[i]
			if q.Text == nil {
				continue
			}
			name := fmt.Sprintf("%s#%d", d.ExamID, q.ID)
			if p := filledProgram(q); p != "" {
				c.programs = append(c.programs, corpusProgram{name, Fingerprint(p)})
			}
			c.stems = append(c.stems, corpusProgram{name, stemGrams(q.Text)})
		}
	}
	return c, nil
}

// filledProgram is a question's program with its answer filled in, or the
// reference for questions without a visible program.
func filledProgram(q *examdata.Question) string {
	t := q.Text
	p := t.Program()
	if p == "" {
		if t.Verify != nil {
			return t.Verify.Reference
		}
		return ""
	}
	if o := t.Option(q.SimpleAnswer); o != nil {
		if filled, _, err := Fill(p, o.Fill); err == nil {
			return filled
		}
	}
	return p
}

// Dedup checks batch d against the corpus and itself. Imported batches
// with d's own exam ID are ignored, so a batch can be rechecked after
// import. It returns errors and warnings by question ID.
func (c *Corpus) Dedup(d *examdata.ExamData) (errs, warns map[int][]string) {
	errs, warns = map[int][]string{}, map[int][]string{}
	prefix := d.ExamID + "#"
	prev := c.previousBatch(d.ExamID)
	algos := map[string]int{}
	for i := range d.Questions {
		q := &d.Questions[i]
		if q.Text == nil {
			continue
		}
		fp := Fingerprint(filledProgram(q))
		for _, p := range c.programs {
			if strings.HasPrefix(p.name, prefix) {
				continue
			}
			if s := Jaccard(fp, p.grams); s >= ProgramSimilarityLimit {
				errs[q.ID] = append(errs[q.ID], fmt.Sprintf("program is %.0f%% similar to %s", s*100, p.name))
			}
		}
		for j := range d.Questions[:i] {
			o := &d.Questions[j]
			if o.Text == nil {
				continue
			}
			if s := Jaccard(fp, Fingerprint(filledProgram(o))); s >= ProgramSimilarityLimit {
				errs[q.ID] = append(errs[q.ID], fmt.Sprintf("program is %.0f%% similar to q%d of this batch", s*100, o.ID))
			}
		}
		if a := Algorithm(q); a != "" {
			if other, dup := algos[a]; dup {
				errs[q.ID] = append(errs[q.ID], fmt.Sprintf("algorithm %s is already used by q%d of this batch", a, other))
			} else {
				algos[a] = q.ID
			}
			if prev != nil {
				for j := range prev.Questions {
					pq := &prev.Questions[j]
					if pq.ID == q.ID && Algorithm(pq) == a {
						errs[q.ID] = append(errs[q.ID], fmt.Sprintf("algorithm %s was in the same slot of %s", a, prev.ExamID))
					}
				}
			}
		}
		sg := stemGrams(q.Text)
		for _, s := range c.stems {
			if strings.HasPrefix(s.name, prefix) {
				continue
			}
			if sim := Jaccard(sg, s.grams); sim >= StemSimilarityLimit {
				warns[q.ID] = append(warns[q.ID], fmt.Sprintf("stem is %.0f%% similar to %s", sim*100, s.name))
			}
		}
	}
	return errs, warns
}

// previousBatch returns the imported batch generated just before examID.
func (c *Corpus) previousBatch(examID string) *examdata.ExamData {
	var best string
	for id := range c.batches {
		if id < examID && id > best {
			best = id
		}
	}
	return c.batches[best]
}
