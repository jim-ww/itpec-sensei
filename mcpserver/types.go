package mcpserver

import (
	"encoding/json"

	"github.com/jim-ww/itpec-sensei/core"
)

type listTopicsOut struct {
	TopicsAM    []string `json:"topicsAm,omitempty"`
	TopicsPM    []string `json:"topicsPm,omitempty"`
	TopicsOther []string `json:"topicsOther,omitempty"`
	Exams       []string `json:"exams"`
	// GeneratedExams lists generated Subject B batches (text questions),
	// which never mix with real exams in any stats.
	GeneratedExams []generatedExamOut `json:"generatedExams,omitempty"`
}

type generatedExamOut struct {
	ExamID    string         `json:"examId"`
	Questions int            `json:"questions"`
	Status    map[string]int `json:"status" jsonschema:"question count per verification status"`
}

type listTagsOut struct {
	Tags []string `json:"tags"`
}

type getNextQuestionIn struct {
	Topic             string   `json:"topic,omitempty" jsonschema:"filter by topic"`
	ExamID            string   `json:"examId,omitempty" jsonschema:"filter by exam id"`
	Tags              []string `json:"tags,omitempty" jsonschema:"filter by tag(s) — matches a question carrying ANY of these tags, not all of them; see list_tags for known values"`
	Mode              string   `json:"mode,omitempty" jsonschema:"random | review (spaced repetition: questions due under a Leitner-box schedule based on your answer history) | weak (weighted towards topics with lower accuracy, including ones you haven't tried yet) | sequential (lowest-numbered question first, skipping ones already answered this session — advances through the pool in order across calls), default random"`
	Unanswered        bool     `json:"unanswered,omitempty" jsonschema:"if true, restrict the pool to questions you've never answered in any session"`
	LightMode         bool     `json:"lightMode,omitempty" jsonschema:"if true, return the image with its original (light) colors instead of the default inverted (dark) version"`
	ContinueSessionID int64    `json:"continueSessionId,omitempty" jsonschema:"only meaningful on the first get_next_question call of a conversation (once a session is active, further calls just keep using it): attach to this not-completed session id instead of starting a new one, so answers keep accumulating in it — get its id from get_sessions with incompleteOnly=true. Its stored topic/examId become the defaults for this and later calls unless overridden."`
	RepeatSessionID   int64    `json:"repeatSessionId,omitempty" jsonschema:"only meaningful on the first get_next_question call of a conversation: start a brand-new session reusing another session's topic/examId/mode (get its id from get_sessions) — that session need not be incomplete. Mutually exclusive with continueSessionId."`
	Source            string   `json:"source,omitempty" jsonschema:"real (default) | generated — generated draws only from generated Subject B batches (text questions, no image); the two are never mixed. An examId starting with GEN- implies generated."`
}

// subAnswerKey identifies one blank of a multi-part (Part B sq/bq) question
// without revealing its answer — sq is the sub-question number, bq (if
// present) the blank label within it, e.g. "A".."E".
type subAnswerKey struct {
	SQ int    `json:"sq"`
	BQ string `json:"bq,omitempty"`
}

func subAnswerKeysFor(subAnswers []core.SubAnswer) []subAnswerKey {
	if len(subAnswers) == 0 {
		return nil
	}
	keys := make([]subAnswerKey, len(subAnswers))
	for i, sa := range subAnswers {
		keys[i] = subAnswerKey{SQ: sa.SQ, BQ: sa.BQ}
	}
	return keys
}

type getNextQuestionOut struct {
	SessionID  int64          `json:"sessionId" jsonschema:"pass verbatim to submit_answer"`
	QuestionID string         `json:"questionId" jsonschema:"opaque id, pass verbatim to submit_answer"`
	ExamID     string         `json:"examId"`
	Number     int            `json:"number" jsonschema:"question number within examId; pass both to get_question to look this exact question back up (e.g. to re-fetch, toggle lightMode, or reveal the answer)"`
	ImageURL   string         `json:"imageUrl,omitempty" jsonschema:"the question text/diagrams/choices live ONLY in this image, not in any other field — YOU must fetch/view it before answering, and transcribe it to the user as-is (don't reword/paraphrase unless asked); also put this in a markdown image link so the user can see it"`
	ImageMode  string         `json:"imageMode" jsonschema:"\"dark\" (colors inverted, the default) or \"light\" (original colors) — which one the imageUrl/embedded image actually is"`
	SubParts   []subAnswerKey `json:"subParts,omitempty" jsonschema:"present only for a multi-part (Part B) question with several blanks — one entry per blank, in submission order. When set, submit_answer's answer must be a comma-separated list of one letter per entry here, in this exact order, not a single letter."`
	textPayload
}

type submitAnswerIn struct {
	SessionID   int64  `json:"sessionId" jsonschema:"session id from a prior get_next_question call in this conversation"`
	QuestionID  string `json:"questionId" jsonschema:"the opaque questionId returned by get_next_question"`
	Answer      string `json:"answer" jsonschema:"ONLY the answer letter(s) the user themself just stated for this exact question — never call this tool with a letter the AI picked, guessed, or recalled from earlier context. For a multi-part (Part B) question — see subParts on get_next_question/get_question — pass one letter per blank as a comma-separated list, in subParts order, e.g. \"c,b,c,b,a\"; each blank is graded independently. If the user says (in any wording) that they don't know, or hasn't actually answered yet, pass the literal string \"idk\" instead of guessing on their behalf or relaying their exact words; \"idk\" is graded as incorrect but recorded distinctly from a wrong guess"`
	TimedOut    bool   `json:"timedOut,omitempty"`
	TimeTakenMs int    `json:"timeTakenMs,omitempty"`
}

type submitAnswerOut struct {
	Correct bool `json:"correct" jsonschema:"true only if every blank was correct — for a multi-part question, check score for partial credit"`
	// Score is 1.0 for a fully correct answer, 0.0..1.0 for a multi-part
	// question with some but not all blanks correct.
	Score         float64           `json:"score"`
	CorrectAnswer string            `json:"correctAnswer,omitempty" jsonschema:"the correct answer — a single letter, or for a multi-part question \"sq[bq]=answer\" pairs space-separated in submission order — tell the user this when they got it wrong, partially wrong, or didn't know"`
	Topic         string            `json:"topic,omitempty"`
	OptionReport  []optionReportOut `json:"optionReport,omitempty" jsonschema:"generated questions only: for code questions, for each wrong option the check that rejected it (e.g. a call returning the wrong value); for security questions, why each option is right or wrong — use it when explaining the answer"`
	Assisted      bool              `json:"assisted,omitempty" jsonschema:"the answer came after preview_option ran the program; it is recorded but doesn't count towards accuracy"`
}

type undoLastAnswerIn struct {
	SessionID int64 `json:"sessionId,omitempty" jsonschema:"if set, only undo within this session; default 0 = the most recent attempt across all sessions"`
}

type undoLastAnswerOut struct {
	QuestionID string `json:"questionId"`
	ExamID     string `json:"examId"`
	Topic      string `json:"topic"`
	Answer     string `json:"answer"`
	Correct    bool   `json:"correct"`
	AnsweredAt string `json:"answeredAt"`
}

type getProgressSummaryIn struct {
	Topic            string   `json:"topic,omitempty" jsonschema:"filter by topic; combines with tags/examId/part"`
	Tags             []string `json:"tags,omitempty" jsonschema:"filter to questions carrying ANY of these tags; combines with topic/examId/part"`
	ExamID           string   `json:"examId,omitempty" jsonschema:"filter by exam id; combines with topic/tags/part"`
	Part             string   `json:"part,omitempty" jsonschema:"am | pm; combines with topic/tags/examId"`
	Period           string   `json:"period,omitempty" jsonschema:"week | month | all, default all"`
	StartedExamsOnly bool     `json:"startedExamsOnly,omitempty" jsonschema:"if true, examStats lists only exams with at least one question seen, instead of every exam in the bank"`
	WeakestTags      int      `json:"weakestTags,omitempty" jsonschema:"how many of the weakest tags to include in tagStats (by lowest accuracy, min. 3 attempts each), sorted weakest first; default (or 0) is 10, pass -1 for unlimited"`
	Source           string   `json:"source,omitempty" jsonschema:"real (default) | generated — generated returns only the generated section (generated field), never mixed with real stats"`
}

type partStatOut struct {
	Part         string  `json:"part"` // "am" | "pm" | "other"
	Answered     int     `json:"answered"`
	Correct      int     `json:"correct"`
	Accuracy     float64 `json:"accuracy" jsonschema:"correct/answered for this part — not how much of the part's question pool you've covered"`
	AvgTimeMs    float64 `json:"avgTimeMs,omitempty" jsonschema:"only from attempts answered under a time constraint (session or per-question limit) — untimed practice is excluded so it doesn't skew this"`
	MedianTimeMs float64 `json:"medianTimeMs,omitempty" jsonschema:"same restriction as avgTimeMs"`
}

type topicStatOut struct {
	Topic    string  `json:"topic"`
	Part     string  `json:"part,omitempty" jsonschema:"am | pm | other — which exam part this topic's questions come from; empty if the topic spans more than one part"`
	Answered int     `json:"answered"`
	Correct  int     `json:"correct"`
	Accuracy float64 `json:"accuracy" jsonschema:"correct/answered for this topic — not how much of the topic's question pool you've covered"`
}

type tagStatOut struct {
	Tag      string  `json:"tag"`
	Answered int     `json:"answered"`
	Correct  int     `json:"correct"`
	Accuracy float64 `json:"accuracy" jsonschema:"correct/answered for this tag — not how much of the tag's question pool you've covered"`
}

type examStatOut struct {
	ExamID         string  `json:"examId"`
	Answered       int     `json:"answered" jsonschema:"attempts on this exam's questions — a question answered twice counts twice"`
	Correct        int     `json:"correct"`
	Accuracy       float64 `json:"accuracy" jsonschema:"correct/answered for this exam — not how much of the exam's question pool you've covered, see coverage"`
	QuestionsSeen  int     `json:"questionsSeen" jsonschema:"distinct questions of this exam answered at least once — repeats of the same question count once"`
	TotalQuestions int     `json:"totalQuestions" jsonschema:"questions this exam has in the current scope; 0 for the Unknown bucket (attempts on questions no longer in the bank)"`
	Coverage       float64 `json:"coverage" jsonschema:"questionsSeen/totalQuestions — how much of the exam has been worked through; exams never attempted are included with coverage 0"`
}

type getProgressSummaryOut struct {
	Answered    int                    `json:"answered"`
	Streak      int                    `json:"streak"`
	MaxStreak   int                    `json:"maxStreak"`
	ReviewQueue int                    `json:"reviewQueue" jsonschema:"count of questions currently due under the spaced-repetition (Leitner-box) schedule; use mode=review on get_next_question to draw from it"`
	TotalTimeMs int64                  `json:"totalTimeMs" jsonschema:"total time spent answering, summed across all recorded attempts in scope, in milliseconds"`
	PartStats   []partStatOut          `json:"partStats"`
	TopicStats  []topicStatOut         `json:"topicStats,omitempty"`
	ExamStats   []examStatOut          `json:"examStats,omitempty"`
	TagStats    []tagStatOut           `json:"tagStats,omitempty" jsonschema:"weakest tags only (see weakestTags input), not the full tag vocabulary"`
	Generated   *core.GeneratedSummary `json:"generated,omitempty" jsonschema:"with source=generated: accuracy, timing, review queue, per-topic and per-batch stats, batch calibration flags and the arithmetic-load breakdown of generated questions"`
}

type getQuestionIn struct {
	ExamID       string `json:"examId" jsonschema:"exam id, e.g. 2025A_FE-A"`
	Number       int    `json:"number" jsonschema:"question number within the exam"`
	RevealAnswer bool   `json:"revealAnswer,omitempty" jsonschema:"if true, include the correct answer (topic is also included, but not a canned explanation — explain it yourself)"`
	LightMode    bool   `json:"lightMode,omitempty" jsonschema:"if true, return the image with its original (light) colors instead of the default inverted (dark) version"`
}

type getQuestionOut struct {
	SessionID    int64            `json:"sessionId,omitempty" jsonschema:"pass verbatim to submit_answer; only set when revealAnswer is false, since a revealed answer isn't meant to be graded"`
	QuestionID   string           `json:"questionId"`
	ExamID       string           `json:"examId"`
	Number       int              `json:"number"`
	ImageURL     string           `json:"imageUrl,omitempty" jsonschema:"the question text/diagrams/choices live ONLY in this image, not in any other field — YOU must fetch/view it before answering, and transcribe it to the user as-is (don't reword/paraphrase unless asked); also put this in a markdown image link so the user can see it"`
	ImageMode    string           `json:"imageMode" jsonschema:"\"dark\" (colors inverted, the default) or \"light\" (original colors) — which one the imageUrl actually is"`
	Topic        string           `json:"topic,omitempty"`
	Tags         []string         `json:"tags,omitempty"`
	Answer       json.RawMessage  `json:"answer,omitempty"`
	SimpleAnswer string           `json:"simpleAnswer,omitempty"`
	SubAnswers   []core.SubAnswer `json:"subAnswers,omitempty"`
	SubParts     []subAnswerKey   `json:"subParts,omitempty" jsonschema:"present only for a multi-part (Part B) question with several blanks, when revealAnswer is false — one entry per blank, in submission order. When set, submit_answer's answer must be a comma-separated list of one letter per entry here, in this exact order, not a single letter."`
	textPayload
}

type openQuestionImageIn struct {
	ExamID    string `json:"examId" jsonschema:"exam id, e.g. 2025A_FE-A"`
	Number    int    `json:"number" jsonschema:"question number within the exam"`
	LightMode bool   `json:"lightMode,omitempty" jsonschema:"if true, open the original (light) colors instead of the default inverted (dark) version"`
}

type openQuestionImageOut struct {
	Opened    bool   `json:"opened"`
	Viewer    string `json:"viewer" jsonschema:"the local command used to open the image"`
	ImageMode string `json:"imageMode" jsonschema:"\"dark\" or \"light\" — which one was opened"`
}

type getHistoryIn struct {
	Topic  string   `json:"topic,omitempty" jsonschema:"filter by topic; combines with tags/examId/part"`
	Tags   []string `json:"tags,omitempty" jsonschema:"filter to questions carrying ANY of these tags; combines with topic/examId/part"`
	ExamID string   `json:"examId,omitempty" jsonschema:"filter by exam id; combines with topic/tags/part"`
	Part   string   `json:"part,omitempty" jsonschema:"am | pm; combines with topic/tags/examId"`
	Order  string   `json:"order,omitempty" jsonschema:"newest | oldest, default newest"`
	Limit  int      `json:"limit,omitempty" jsonschema:"max attempts to return, default 20"`
	Source string   `json:"source,omitempty" jsonschema:"real (default) | generated; an examId starting with GEN- implies generated"`
}

type historyAttempt struct {
	QuestionID  string   `json:"questionId"`
	ExamID      string   `json:"examId"`
	Topic       string   `json:"topic"`
	Tags        []string `json:"tags,omitempty"`
	Answer      string   `json:"answer"`
	Correct     bool     `json:"correct"`
	TimedOut    bool     `json:"timedOut"`
	TimeTakenMs int      `json:"timeTakenMs,omitempty"`
	AnsweredAt  string   `json:"answeredAt"`
}

type getHistoryOut struct {
	Attempts []historyAttempt `json:"attempts"`
}

type getExamIn struct {
	ExamID string `json:"examId" jsonschema:"exam id, e.g. 2025A_FE-A"`
}

type getExamOut struct {
	ExamID          string  `json:"examId"`
	Name            string  `json:"name,omitempty"`
	Date            string  `json:"date,omitempty"`
	Part            string  `json:"part,omitempty"`
	DurationMinutes int     `json:"durationMinutes,omitempty"`
	TotalQuestions  int     `json:"totalQuestions"`
	Answered        int     `json:"answered" jsonschema:"attempts on this exam's questions — a question answered twice counts twice"`
	Correct         int     `json:"correct"`
	Accuracy        float64 `json:"accuracy" jsonschema:"correct/answered — not how much of the exam has been covered, see coverage"`
	QuestionsSeen   int     `json:"questionsSeen" jsonschema:"distinct questions of this exam answered at least once"`
	Coverage        float64 `json:"coverage" jsonschema:"questionsSeen/totalQuestions — how much of the exam has been worked through"`
}

type getSessionsIn struct {
	ExamID         string `json:"examId,omitempty" jsonschema:"filter by exam id; combines with part (topic/tags not supported — a session isn't scoped to one topic); ignored when incompleteOnly is true"`
	Part           string `json:"part,omitempty" jsonschema:"am | pm; combines with examId; ignored when incompleteOnly is true"`
	Order          string `json:"order,omitempty" jsonschema:"newest | oldest, default newest"`
	Limit          int    `json:"limit,omitempty" jsonschema:"max sessions to return, default 20"`
	IncompleteOnly bool   `json:"incompleteOnly,omitempty" jsonschema:"only return sessions that never finished cleanly (interrupted, or the process was killed before it could mark completion) — use to find a session id to pass as continueSessionId to get_next_question"`
	Source         string `json:"source,omitempty" jsonschema:"real (default) | generated; ignored when incompleteOnly is true"`
}

type sessionSummary struct {
	ID               int64   `json:"id"`
	StartedAt        string  `json:"startedAt"`
	EndedAt          string  `json:"endedAt,omitempty"`
	DurationMs       int64   `json:"durationMs,omitempty" jsonschema:"sum of time taken across the session's attempts, in milliseconds — active answering time, not wall-clock startedAt-to-endedAt (which can include long AFK gaps)"`
	AvgTimeMs        float64 `json:"avgTimeMs,omitempty" jsonschema:"durationMs / answered — this session's own average time per question, regardless of whether it was timed"`
	ExamID           string  `json:"examId,omitempty"`
	Topic            string  `json:"topic,omitempty"`
	Mode             string  `json:"mode"`
	OrderStrategy    string  `json:"orderStrategy"`
	TimeLimitSeconds int     `json:"timeLimitSeconds,omitempty"`
	ExitReason       string  `json:"exitReason,omitempty"`
	Answered         int     `json:"answered"`
	Correct          int     `json:"correct"`
}

type getSessionsOut struct {
	Sessions []sessionSummary `json:"sessions"`
}

type optionReportOut struct {
	Label  string `json:"label"`
	Reason string `json:"reason"`
}

type previewOptionIn struct {
	QuestionID string `json:"questionId" jsonschema:"a generated question's id"`
	Option     string `json:"option" jsonschema:"the option letter to fill in"`
	Run        bool   `json:"run,omitempty" jsonschema:"also run the stem's example calls with this option; marks the user's next answer to this question as assisted (not counted in accuracy)"`
}

type previewOptionOut struct {
	Program  string   `json:"program" jsonschema:"the program with the option's text inserted, marked »like this«; show it to the user as a code block"`
	Results  []string `json:"results,omitempty" jsonschema:"with run: what each stem example printed or returned"`
	Assisted bool     `json:"assisted,omitempty"`
}

type reportQuestionIn struct {
	QuestionID string `json:"questionId" jsonschema:"a generated question's id"`
	Reason     string `json:"reason" jsonschema:"what the user says is wrong with it"`
}

type reportQuestionOut struct {
	Reported bool `json:"reported"`
}
