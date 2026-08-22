package examdata

import (
	"encoding/json"
	"testing"
)

func TestDecodeAnswer(t *testing.T) {
	tests := []struct {
		name         string
		raw          string
		wantSimple   string
		wantSubCount int
	}{
		{"empty", ``, "", 0},
		{"simple string", `"C"`, "C", 0},
		{"sub answers", `[{"sq":1,"bq":"A","answer":"c"},{"sq":2,"answer":"d"}]`, "", 2},
		{"malformed", `123`, "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := &Question{}
			if tt.raw != "" {
				q.Answer = json.RawMessage(tt.raw)
			}
			q.DecodeAnswer()
			if q.SimpleAnswer != tt.wantSimple {
				t.Errorf("SimpleAnswer = %q, want %q", q.SimpleAnswer, tt.wantSimple)
			}
			if len(q.SubAnswers) != tt.wantSubCount {
				t.Errorf("len(SubAnswers) = %d, want %d", len(q.SubAnswers), tt.wantSubCount)
			}
		})
	}
}

func TestQuestionTopic(t *testing.T) {
	tests := []struct {
		name string
		q    Question
		want string
	}{
		{"nil explanation", Question{}, "Uncategorized"},
		{"empty topic", Question{Explanation: &Explanation{Topic: ""}}, "Uncategorized"},
		{"set topic", Question{Explanation: &Explanation{Topic: "Networking"}}, "Networking"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.q.Topic(); got != tt.want {
				t.Errorf("Topic() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestQuestionGlobalID(t *testing.T) {
	q := Question{ExamID: "2018A_FE-AM", ID: 7}
	if got, want := q.GlobalID(), "2018A_FE-AM#7"; got != want {
		t.Errorf("GlobalID() = %q, want %q", got, want)
	}
}

func TestQuestionImageRelPath(t *testing.T) {
	q := Question{ExamID: "2018A_FE-AM", ImageURL: "https://example.com/some/path/q7.png"}
	if got, want := q.ImageRelPath(), "2018A_FE-AM/q7.png"; got != want {
		t.Errorf("ImageRelPath() = %q, want %q", got, want)
	}
}
