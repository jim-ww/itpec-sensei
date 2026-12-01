package termui

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jim-ww/itpec-sensei/examdata"
	"github.com/jim-ww/itpec-sensei/subjectb"
)

func testQuestions(t *testing.T) []examdata.Question {
	t.Helper()
	raw, err := os.ReadFile("../subjectb/testdata/GEN-9999_FE-B.json")
	require.NoError(t, err)
	var d examdata.ExamData
	require.NoError(t, json.Unmarshal(raw, &d))
	return d.Questions
}

func TestRenderQuestionPlain(t *testing.T) {
	qs := testQuestions(t)
	out := RenderQuestion(qs[0].Text, QuestionStyle{Width: 60})
	assert.Contains(t, out, "[Program]")
	assert.Contains(t, out, "  if ([ A ])")
	assert.Contains(t, out, "    index ← [ C ]")
	assert.Contains(t, out, "Answer group")
	assert.Contains(t, out, "│ b) │ index > max │ index + 1 │ index - 1 │")
	assert.NotContains(t, out, "reference", "no verification data")
	for _, l := range strings.Split(out, "\n") {
		if !strings.HasPrefix(l, "  ") && !strings.HasPrefix(l, "global") && !strings.HasPrefix(l, "│") {
			assert.LessOrEqual(t, len([]rune(l)), 60, l)
		}
	}

	single := RenderQuestion(qs[2].Text, QuestionStyle{Width: 80})
	assert.Contains(t, single, "is output is [   ].")
	assert.Contains(t, single, "  c) 3\n")
}

func TestRenderQuestionTables(t *testing.T) {
	txt := &examdata.Text{
		Instruction: "Select ⟦A⟧.",
		Blanks:      []string{"A"},
		Blocks: []examdata.Block{
			{Table: &examdata.Table{Caption: "Table 1 Grades", Header: []string{"Score", "Grade"}, Rows: [][]string{{"80 or more", "⟦A⟧"}}}},
			{ClassTable: &examdata.ClassTable{Class: "Node", Members: [][]string{{"val", "integer", "the value"}}}},
		},
		Options: []examdata.Option{{Label: "a", Fill: map[string]string{"A": "x ← 1\ny ← 2"}}},
	}
	out := RenderQuestion(txt, QuestionStyle{})
	assert.Contains(t, out, "Table 1 Grades\n┌")
	assert.Contains(t, out, "│ Member variable │ Type    │ Description │")
	assert.Contains(t, out, "  a)\n      x ← 1\n      y ← 2\n")
}

func TestRenderProgramMarks(t *testing.T) {
	src, spans, err := subjectb.Fill("x ← ⟦A⟧ + 1", map[string]string{"A": "y"})
	require.NoError(t, err)
	assert.Equal(t, "x ← »y« + 1", RenderProgram(src, spans, false, QuestionStyle{}))
	colored := RenderProgram(src, spans, false, QuestionStyle{Colors: true})
	assert.Contains(t, colored, "\x1b[")
	assert.Equal(t, "x ← y + 1", stripANSI(colored))
}

func TestHighlight(t *testing.T) {
	st := QuestionStyle{Colors: true, Highlight: true}
	out := RenderProgram("○integer: f()\n  return ⟦A⟧ + 1 // c", nil, false, st)
	assert.Equal(t, "○integer: f()\n  return  A  + 1 // c", stripANSI(out))
	assert.Contains(t, out, "\x1b[34;1mreturn")
	assert.Contains(t, out, "\x1b[35m1")
	assert.Contains(t, out, "\x1b[7m A ")

	plain := RenderProgram("  return 1", nil, false, QuestionStyle{Colors: true})
	assert.Equal(t, "  return 1", stripANSI(plain))
	assert.NotContains(t, plain, "\x1b[34")
}

func TestRenderMarkdownProgram(t *testing.T) {
	out := RenderQuestion(testQuestions(t)[1].Text, QuestionStyle{Markdown: true})
	assert.Contains(t, out, "[Program]\n\n```\n○sort(integer []: arg)")
	assert.Contains(t, out, "  output A\n```\n")
}

func TestRenderSecurity(t *testing.T) {
	txt := &examdata.Text{
		Kind:        examdata.KindSecurity,
		Instruction: "From the answer group below, select the most appropriate combination of answers to be inserted into ⟦A⟧ and ⟦B⟧ in the description.",
		Blanks:      []string{"A", "B"},
		Blocks: []examdata.Block{
			{Sequence: &examdata.Sequence{Caption: "Figure 1 File upload", Messages: []examdata.Arrow{
				{From: "Client", To: "Server", Label: "Upload(⟦A⟧(file))"}, {From: "Server", To: "Database", Label: "Store(file)"}}}},
			{Topology: &examdata.Topology{Caption: "Figure 2 Network", Zones: []examdata.Zone{{Name: "DMZ", Nodes: []string{"Web server", "Mail server"}}},
				Links: []examdata.Arrow{{From: "Firewall", To: "Internet"}}}},
			{Diagram: &examdata.Diagram{Caption: "Figure 3 Token storage", Components: []string{"Browser", "  Local storage (* token stored here)"},
				Arrows: []examdata.Arrow{{From: "Browser", To: "API server", Label: "HTTPS"}}}},
		},
		Options: []examdata.Option{
			{Label: "a", Fill: map[string]string{"A": "encryption with the recipient's public key, so that only the recipient can read it", "B": "digital signature"}},
			{Label: "b", Fill: map[string]string{"A": "hash", "B": "MAC"}},
		},
	}
	out := RenderQuestion(txt, QuestionStyle{Width: 60})
	assert.Contains(t, out, "Figure 1 File upload\n  1. Client → Server: Upload([ A ](file))\n  2. Server → Database: Store(file)\n")
	assert.Contains(t, out, "  DMZ: Web server, Mail server\n  Links:\n    Firewall — Internet\n")
	assert.Contains(t, out, "  Components:\n    Browser\n      Local storage (* token stored here)\n  Connections:\n    Browser → API server: HTTPS\n")
	for _, l := range strings.Split(out, "\n") {
		assert.LessOrEqual(t, len([]rune(l)), 60, l)
	}
	assert.Contains(t, out, "│ a) │")
}
