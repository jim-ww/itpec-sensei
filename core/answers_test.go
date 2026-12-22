package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeIdk(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"question mark sentinel", "?", "idk"},
		{"lowercase idk", "idk", "idk"},
		{"uppercase IDK", "IDK", "idk"},
		{"mixed case IdK", "IdK", "idk"},
		{"regular answer untouched", "A", "A"},
		{"empty string untouched", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, normalizeIdk(tt.in))
		})
	}
}

func TestGradeAnswer(t *testing.T) {
	simple := &Question{SimpleAnswer: "A"}
	multiPart := &Question{SubAnswers: []SubAnswer{{SQ: 1, Answer: "c"}, {SQ: 2, Answer: "d"}}}
	fiveBlank := &Question{SubAnswers: []SubAnswer{
		{SQ: 1, BQ: "A", Answer: "c"}, {SQ: 1, BQ: "B", Answer: "b"}, {SQ: 1, BQ: "C", Answer: "c"},
		{SQ: 1, BQ: "D", Answer: "b"}, {SQ: 1, BQ: "E", Answer: "a"},
	}}
	noAnswer := &Question{}

	tests := []struct {
		name        string
		q           *Question
		answer      string
		wantScore   float64
		wantCorrect bool
	}{
		{"exact match", simple, "A", 1, true},
		{"case insensitive match", simple, "a", 1, true},
		{"whitespace trimmed", simple, "  A  ", 1, true},
		{"wrong letter", simple, "B", 0, false},
		{"idk sentinel never matches", simple, "idk", 0, false},
		{"multi-part all correct", multiPart, "c,d", 1, true},
		{"multi-part case insensitive", multiPart, "C,D", 1, true},
		{"multi-part first blank only, matches first sub-answer position but not second", multiPart, "c", 0.5, false},
		{"multi-part all wrong", multiPart, "d,c", 0, false},
		{"five-blank partial credit", fiveBlank, "c,b,c,b,x", 0.8, false},
		{"five-blank all correct", fiveBlank, "c,b,c,b,a", 1, true},
		{"five-blank none given", fiveBlank, "", 0, false},
		{"question with no answer never grades correct", noAnswer, "", 0, false},
		{"question with no answer never grades correct nonempty", noAnswer, "A", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score, correct := gradeAnswer(tt.q, tt.answer)
			assert.InDelta(t, tt.wantScore, score, 0.0001)
			assert.Equal(t, tt.wantCorrect, correct)
		})
	}
}

func TestAnswerLabel(t *testing.T) {
	tests := []struct {
		name string
		q    *Question
		want string
	}{
		{"simple answer wins", &Question{SimpleAnswer: "A", SubAnswers: []SubAnswer{{Answer: "z"}}}, "A"},
		{"multi-part joins all sub-answers in order", &Question{SubAnswers: []SubAnswer{{SQ: 1, Answer: "c"}, {SQ: 2, Answer: "d"}}}, "1=c 2=d"},
		{"multi-part with bq labels", &Question{SubAnswers: []SubAnswer{{SQ: 1, BQ: "A", Answer: "c"}, {SQ: 1, BQ: "B", Answer: "b"}}}, "1A=c 1B=b"},
		{"neither set returns empty", &Question{}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, AnswerLabel(tt.q))
		})
	}
}

func TestValidAnswerShape(t *testing.T) {
	simple := &Question{SimpleAnswer: "A"}
	multiPart := &Question{SubAnswers: []SubAnswer{{SQ: 1, Answer: "c"}, {SQ: 2, Answer: "d"}}}
	tests := []struct {
		name   string
		q      *Question
		answer string
		want   bool
	}{
		{"single letter", simple, "a", true},
		{"padded letter", simple, " B ", true},
		{"comma alone", simple, ",", false},
		{"trailing comma", simple, "a,", false},
		{"two letters for one blank", simple, "a,b", false},
		{"word", simple, "ab", false},
		{"empty", simple, "", false},
		{"digit", simple, "1", false},
		{"one per blank", multiPart, "c,d", true},
		{"spaces around commas", multiPart, "c, d", true},
		{"too few", multiPart, "c", false},
		{"too many", multiPart, "c,d,a", false},
		{"commas only", multiPart, ",", false},
		{"empty part", multiPart, "c,", false},
		{"select-two blank", multiPart, "c,be", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, validAnswerShape(tt.q, tt.answer))
		})
	}
}
