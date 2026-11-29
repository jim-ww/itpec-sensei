package subjectb

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jim-ww/itpec-sensei/examdata"
)

func loadTestBatch(t *testing.T) *examdata.ExamData {
	t.Helper()
	raw, err := os.ReadFile("testdata/GEN-9999_FE-B.json")
	require.NoError(t, err)
	var d examdata.ExamData
	require.NoError(t, json.Unmarshal(raw, &d))
	for i := range d.Questions {
		d.Questions[i].ExamID = d.ExamID
		d.Questions[i].DecodeAnswer()
	}
	return &d
}

// realProgram returns a pseudo/testdata program without its header comment.
func realProgram(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile("../pseudo/testdata/" + name)
	require.NoError(t, err)
	src := regexp.MustCompile(`(?s)^/\*.*?\*/\n`).ReplaceAllString(string(raw), "")
	return strings.TrimRight(src, "\n")
}

func normalize(s string) string {
	s = regexp.MustCompile(`/\*.*?\*/`).ReplaceAllString(s, "")
	var lines []string
	for _, l := range strings.Split(s, "\n") {
		l = strings.Join(strings.Fields(l), " ")
		switch {
		case l == "":
		case strings.HasPrefix(l, "←") && len(lines) > 0:
			lines[len(lines)-1] += " " + l
		default:
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, "\n")
}

func TestFillMatchesRealPrograms(t *testing.T) {
	d := loadTestBatch(t)
	tests := []struct {
		id   int
		file string
	}{
		{1, "2024a_q08_stack.pseudo"},
		{2, "2024b_q11_insertion_sort.pseudo"},
		{4, "2024a_q12_palindrome.pseudo"},
	}
	for _, tt := range tests {
		q := d.Questions[tt.id-1]
		filled, _, err := Fill(q.Text.Program(), q.Text.Option(q.SimpleAnswer).Fill)
		require.NoError(t, err)
		assert.Equal(t, normalize(realProgram(t, tt.file)), normalize(filled), tt.file)
	}
}

func TestFillStatementBlock(t *testing.T) {
	prog := "○f()\n  while (x)\n    ⟦A⟧\n  endwhile\n  y ← ⟦B⟧ + ⟦B⟧"
	got, spans, err := Fill(prog, map[string]string{"A": "a ← 1\nif (a)\n  b ← 2\nendif", "B": "zz"})
	require.NoError(t, err)
	assert.Equal(t, "○f()\n  while (x)\n    a ← 1\n    if (a)\n      b ← 2\n    endif\n  endwhile\n  y ← zz + zz", got)
	assert.Equal(t, []Span{{2, 4, 9}, {3, 4, 10}, {4, 4, 11}, {5, 4, 9}, {7, 6, 8}, {7, 11, 13}}, spans)
}

func TestFillErrors(t *testing.T) {
	_, _, err := Fill("x ← ⟦A⟧", map[string]string{})
	assert.Error(t, err)
	_, _, err = Fill("x ← ⟦A⟧ + 1", map[string]string{"A": "1\n2"})
	assert.Error(t, err)
}

func TestBlanksIn(t *testing.T) {
	assert.Equal(t, []string{"B", "A"}, BlanksIn("⟦B⟧ x ⟦A⟧ ⟦B⟧"))
	assert.Nil(t, BlanksIn("{1, 2}[3]"))
}
