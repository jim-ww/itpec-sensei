package pseudo

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTokens(t *testing.T) {
	src := "○integer: f(integer array: a) // α\n  x ← ⟦A⟧ + \"s\" /* c */\n  return x²"
	toks := Tokens(src)
	type kt struct {
		k    TokenKind
		text string
	}
	var got []kt
	for _, tk := range toks {
		got = append(got, kt{tk.Kind, tk.Text})
		assert.Equal(t, tk.Text, string([]rune(src)[tk.Start:tk.End]))
	}
	assert.Equal(t, []kt{
		{TokenMarker, "○"}, {TokenType, "integer"}, {TokenOperator, ":"}, {TokenIdent, "f"}, {TokenOperator, "("},
		{TokenType, "integer"}, {TokenType, "array"}, {TokenOperator, ":"}, {TokenIdent, "a"}, {TokenOperator, ")"},
		{TokenComment, "// α"},
		{TokenIdent, "x"}, {TokenOperator, "←"}, {TokenOther, "⟦"}, {TokenIdent, "A"}, {TokenOther, "⟧"},
		{TokenOperator, "+"}, {TokenString, `"s"`}, {TokenComment, "/* c */"},
		{TokenKeyword, "return"}, {TokenIdent, "x"}, {TokenNumber, "²"},
	}, got)
	assert.Equal(t, 3, toks[len(toks)-1].Line)
}

func TestTokensUnterminated(t *testing.T) {
	toks := Tokens("x ← \"abc")
	assert.Equal(t, TokenOther, toks[2].Kind)
	assert.Equal(t, TokenIdent, toks[3].Kind)
}

func TestNotation(t *testing.T) {
	n := Notation()
	assert.True(t, strings.HasPrefix(n, "# Notation"))
	assert.Contains(t, n, "# Semantics")
	assert.Contains(t, n, "for (increase i from 1 to n by 1)")
	assert.NotContains(t, n, "# Not supported")
}
