package core

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// tagsFileName is the sidecar tag file (see pdfparse/tags.json) that ships
// alongside the per-exam JSON files in the data directory. It is not itself
// an exam file, so LoadBank's exam-file scan skips it and loads it
// separately.
const tagsFileName = "tags.json"

// Bank is the in-memory, read-only index over the downloaded question set.
type Bank struct {
	fsys     fs.FS
	byID     map[string]*Question // keyed by Question.GlobalID()
	byExam   map[string][]*Question
	byTopic  map[string][]*Question
	byTag    map[string][]*Question
	examInfo map[string]ExamInfo
	exams    []string
	topics   []string
	tags     []string
	// topicPartSet collects, per topic, the exam parts its questions come
	// from; reindex derives topicParts from it.
	topicPartSet map[string]map[string]struct{}
	// topicParts maps each topic to the exam part ("am"/"pm") all of its
	// questions come from. Topics whose questions span more than one part (or
	// come from a part-less exam like IT Passport) map to "", grouped as
	// "other" by TopicsByPart.
	topicParts map[string]string
}

// LoadBank parses every exam JSON file under dataDir (the "questions" directory
// produced by extracting the downloaded data archive, see DefaultDataDir) into
// memory and builds lookup indexes.
func LoadBank(dataDir string) (*Bank, error) {
	sub := os.DirFS(dataDir)

	b := &Bank{
		fsys:     sub,
		byID:     make(map[string]*Question),
		byExam:   make(map[string][]*Question),
		byTopic:  make(map[string][]*Question),
		byTag:    make(map[string][]*Question),
		examInfo: make(map[string]ExamInfo),

		topicPartSet: make(map[string]map[string]struct{}),
	}

	entries, err := fs.ReadDir(sub, ".")
	if err != nil {
		return nil, fmt.Errorf("bank: read dir: %w", err)
	}

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") || e.Name() == tagsFileName {
			continue
		}
		raw, err := fs.ReadFile(sub, e.Name())
		if err != nil {
			return nil, fmt.Errorf("bank: read %s: %w", e.Name(), err)
		}
		if err := b.addExam(raw, strings.TrimSuffix(e.Name(), ".json")); err != nil {
			return nil, fmt.Errorf("bank: parse %s: %w", e.Name(), err)
		}
	}
	b.reindex()

	if err := b.loadTags(sub); err != nil {
		return nil, err
	}

	return b, nil
}

// loadTags reads the sidecar tags.json file (globalId -> []tag) if present
// and attaches each question's tags to it, building the byTag index. A
// missing tags.json is not an error — Tags()/byTag simply stay empty (e.g.
// exam parts pdfparse hasn't tagged yet, or a dev fixture with no tags at
// all).
func (b *Bank) loadTags(sub fs.FS) error {
	raw, err := fs.ReadFile(sub, tagsFileName)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("bank: read %s: %w", tagsFileName, err)
	}

	var tagsByQuestion map[string][]string
	if err := json.Unmarshal(raw, &tagsByQuestion); err != nil {
		return fmt.Errorf("bank: parse %s: %w", tagsFileName, err)
	}

	for globalID, qTags := range tagsByQuestion {
		q, ok := b.byID[globalID]
		if !ok {
			continue // tags.json may cover exams/questions not present in this data dir
		}
		q.Tags = qTags
		for _, tag := range qTags {
			b.byTag[tag] = append(b.byTag[tag], q)
		}
	}
	b.reindex()
	return nil
}

// Tags returns all known tags, sorted.
func (b *Bank) Tags() []string {
	return b.tags
}

// Question returns the question with the given global ID (Question.GlobalID()),
// or nil if not found.
func (b *Bank) Question(globalID string) *Question {
	return b.byID[globalID]
}

// QuestionByExamAndNumber looks up a question by its exam ID and per-exam
// question number (as printed to users, e.g. "q34"), rather than by the
// opaque GlobalID.
func (b *Bank) QuestionByExamAndNumber(examID string, number int) *Question {
	return b.byID[examID+"#"+strconv.Itoa(number)]
}

// ExamInfo returns the exam metadata (name, date, duration, question count)
// for one exam ID, or false if the exam ID is unknown.
func (b *Bank) ExamInfo(examID string) (ExamInfo, bool) {
	info, ok := b.examInfo[examID]
	return info, ok
}

// ExamQuestionCount returns how many questions the bank holds for examID —
// the denominator for "how much of this exam have I covered", which is the
// parsed question set rather than ExamInfo.TotalQuestions (they agree today,
// but only the parsed ones can actually be answered).
func (b *Bank) ExamQuestionCount(examID string) int {
	return len(b.byExam[examID])
}

// Exams returns all known exam IDs, sorted.
func (b *Bank) Exams() []string {
	return b.exams
}

// Topics returns all known topics, sorted.
func (b *Bank) Topics() []string {
	return b.topics
}

// TopicsByPart groups all known topics (each already sorted, since b.topics
// is sorted) by the exam part their questions come from. Topics with no
// single-part association — e.g. IT Passport-only topics, or ones spanning
// both AM and PM — are grouped under other.
func (b *Bank) TopicsByPart() (am, pm, other []string) {
	for _, t := range b.topics {
		switch b.topicParts[t] {
		case "am":
			am = append(am, t)
		case "pm":
			pm = append(pm, t)
		default:
			other = append(other, t)
		}
	}
	return am, pm, other
}

// Questions returns questions matching the given filter (topic and/or exam ID; empty = no filter).
func (b *Bank) Questions(topic, examID string) []*Question {
	var pool []*Question
	switch {
	case topic != "" && examID != "":
		for _, q := range b.byTopic[topic] {
			if q.ExamID == examID {
				pool = append(pool, q)
			}
		}
	case topic != "":
		pool = b.byTopic[topic]
	case examID != "":
		pool = b.byExam[examID]
	default:
		pool = make([]*Question, 0, len(b.byID))
		for _, q := range b.byID {
			pool = append(pool, q)
		}
	}
	slices.SortFunc(pool, func(a, b *Question) int { return cmp.Compare(a.GlobalID(), b.GlobalID()) })
	return pool
}

// FilterByTags narrows pool to questions carrying at least one of tags
// (match-any, not match-all — questions are tagged with a handful of
// specific concepts each, so requiring every selected tag would usually
// over-narrow the pool to nothing).
func FilterByTags(pool []*Question, tags []string) []*Question {
	if len(tags) == 0 {
		return pool
	}
	want := make(map[string]struct{}, len(tags))
	for _, t := range tags {
		want[t] = struct{}{}
	}
	var filtered []*Question
	for _, q := range pool {
		for _, t := range q.Tags {
			if _, ok := want[t]; ok {
				filtered = append(filtered, q)
				break
			}
		}
	}
	return filtered
}

// QuestionsForExams returns all questions across the given exam IDs, sorted by ID.
func (b *Bank) QuestionsForExams(examIDs []string) []*Question {
	var pool []*Question
	for _, id := range examIDs {
		pool = append(pool, b.byExam[id]...)
	}
	slices.SortFunc(pool, func(a, b *Question) int { return cmp.Compare(a.GlobalID(), b.GlobalID()) })
	return pool
}

// ExamPart returns "am" or "pm" for an exam ID whose code ends in one of the
// AM/PM (pre-2024 format) or A/B (2024-onward format) session suffixes, or ""
// for exams with no AM/PM distinction (e.g. IT Passport).
func ExamPart(examID string) string {
	_, code, ok := strings.Cut(examID, "_")
	if !ok {
		code = examID
	}
	switch {
	case strings.HasSuffix(code, "-AM"), strings.HasSuffix(code, "-A"):
		return "am"
	case strings.HasSuffix(code, "-PM"), strings.HasSuffix(code, "-B"):
		return "pm"
	default:
		return ""
	}
}

// ExamsByPart returns all known exam IDs whose ExamPart matches part
// ("am" | "pm"), or all exam IDs if part is "" (no filtering).
func (b *Bank) ExamsByPart(part string) []string {
	if part == "" {
		return b.exams
	}
	var matched []string
	for _, id := range b.exams {
		if ExamPart(id) == part {
			matched = append(matched, id)
		}
	}
	return matched
}

// Image lazily decodes and returns the image for a question.
func (b *Bank) Image(q *Question) (image.Image, error) {
	if q.Text != nil {
		return nil, ErrTextQuestion
	}
	name := path.Join("images", q.ImageRelPath())
	f, err := b.fsys.Open(name)
	if err != nil {
		return nil, fmt.Errorf("bank: open image %s: %w", name, err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("bank: decode image %s: %w", name, err)
	}
	return img, nil
}

// InvertImage flips every pixel's RGB channels (alpha untouched), turning a
// light-background question image into a dark one. Shared by the CLI's
// sixel/xdg-open rendering and the MCP server's embedded image content, so
// "dark mode" behaves identically everywhere a question image is displayed.
func InvertImage(img image.Image) image.Image {
	b := img.Bounds()
	dst := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			dst.Set(x, y, color.RGBA{
				R: 255 - uint8(r>>8),
				G: 255 - uint8(g>>8),
				B: 255 - uint8(bl>>8),
				A: uint8(a >> 8),
			})
		}
	}
	return dst
}

// ImagesFS returns the embedded "images" subtree, for serving question images
// over HTTP (e.g. to remote MCP clients that can't read the embedded binary).
func (b *Bank) ImagesFS() (fs.FS, error) {
	return fs.Sub(b.fsys, "images")
}

// addExam parses one exam file and adds its questions to the indexes;
// fallbackID names the exam when the file has no examId. Call reindex
// afterwards.
func (b *Bank) addExam(raw []byte, fallbackID string) error {
	var data ExamData
	if err := json.Unmarshal(raw, &data); err != nil {
		return err
	}
	examID := cmp.Or(data.ExamID, fallbackID)
	if _, dup := b.examInfo[examID]; dup {
		return fmt.Errorf("exam %s loaded twice", examID)
	}
	b.examInfo[examID] = data.ExamInfo

	for i := range data.Questions {
		q := &data.Questions[i]
		q.ExamID = examID
		if q.SimpleAnswer == "" && len(q.SubAnswers) == 0 {
			q.DecodeAnswer()
		}
		b.byID[q.GlobalID()] = q
		b.byExam[examID] = append(b.byExam[examID], q)
		topic := q.Topic()
		b.byTopic[topic] = append(b.byTopic[topic], q)
		if b.topicPartSet[topic] == nil {
			b.topicPartSet[topic] = make(map[string]struct{})
		}
		b.topicPartSet[topic][ExamPart(examID)] = struct{}{}
		for _, tag := range q.Tags {
			b.byTag[tag] = append(b.byTag[tag], q)
		}
	}
	return nil
}

// reindex rebuilds the sorted exam, topic and tag lists and the
// topic-to-part map from the indexes.
func (b *Bank) reindex() {
	b.exams = sortedKeys(b.examInfo)
	b.topics = sortedKeys(b.byTopic)
	b.tags = sortedKeys(b.byTag)
	b.topicParts = make(map[string]string, len(b.topicPartSet))
	for t, parts := range b.topicPartSet {
		if len(parts) == 1 {
			for p := range parts {
				b.topicParts[t] = p
			}
		}
	}
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// GeneratedDirName is the directory under the data dir holding generated
// question batches. It lives next to "questions", which "itpec-sensei
// data" replaces on every update, so batches survive updates.
const GeneratedDirName = "generated"

// IsGenerated reports whether examID names a generated batch (GEN-0001_FE-B).
func IsGenerated(examID string) bool {
	return strings.HasPrefix(examID, "GEN-")
}

// LoadGenerated adds every batch file (*.json) in dir to the bank. A
// missing dir is not an error. Batch exam IDs must start with "GEN-".
func (b *Bank) LoadGenerated(dir string) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("bank: read generated dir: %w", err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return fmt.Errorf("bank: read %s: %w", e.Name(), err)
		}
		id := strings.TrimSuffix(e.Name(), ".json")
		if !IsGenerated(id) {
			return fmt.Errorf("bank: generated batch %s: name must start with GEN-", e.Name())
		}
		if err := b.addExam(raw, id); err != nil {
			return fmt.Errorf("bank: parse %s: %w", e.Name(), err)
		}
	}
	b.reindex()
	return nil
}

// ErrTextQuestion is returned by Image for questions stored as text.
var ErrTextQuestion = errors.New("question is stored as text, it has no image")
