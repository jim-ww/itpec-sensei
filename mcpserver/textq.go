package mcpserver

import (
	"github.com/jim-ww/itpec-sensei/core"
	"github.com/jim-ww/itpec-sensei/subjectb"
	"github.com/jim-ww/itpec-sensei/termui"
)

// textOption is one answer-group row of a text question.
type textOption struct {
	Label string            `json:"label"`
	Fill  map[string]string `json:"fill" jsonschema:"what goes into each blank with this option"`
}

// textPayload is the text form of a generated question, which has no image.
type textPayload struct {
	Format  string       `json:"format,omitempty" jsonschema:"\"text\" for generated questions: the whole question is in text, there is no image"`
	Text    string       `json:"text,omitempty" jsonschema:"the full question as plain text (program in a code block, answer group at the end) — relay it to the user verbatim, without rewording, summarizing or solving it"`
	Blanks  []string     `json:"blanks,omitempty"`
	Options []textOption `json:"options,omitempty"`
	Status  string       `json:"status,omitempty" jsonschema:"verification status; anything but verified/reviewed should be mentioned to the user"`
	Kind    string       `json:"kind,omitempty" jsonschema:"code (Q1–Q16, checked by an interpreter) or security (Q17–Q20, checked only by a blind review)"`
	Marker  string       `json:"marker,omitempty" jsonschema:"status note to show above the question, e.g. \"reviewed, not machine-verified\" for security questions"`
}

func textPayloadFor(q *core.Question) textPayload {
	if q.Text == nil {
		return textPayload{}
	}
	p := textPayload{
		Format: "text",
		Text:   termui.RenderQuestion(q.Text, termui.QuestionStyle{Width: 100, Markdown: true}),
		Blanks: q.Text.Blanks,
		Status: q.Text.Status,
		Kind:   q.Text.Kind,
		Marker: subjectb.StatusMarker(q.Text),
	}
	for _, o := range q.Text.Options {
		p.Options = append(p.Options, textOption{Label: o.Label, Fill: o.Fill})
	}
	return p
}
