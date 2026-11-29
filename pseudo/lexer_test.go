package pseudo

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func kinds(toks []token) []tokKind {
	out := make([]tokKind, len(toks))
	for i, t := range toks {
		out[i] = t.kind
	}
	return out
}

func TestLex(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []tokKind
	}{
		{"unicode assignment", "x ← 5", []tokKind{tokIdent, tokAssign, tokInt, tokEOF}},
		{"ascii assignment", "x <- 5", []tokKind{tokIdent, tokAssign, tokInt, tokEOF}},
		{"unicode operators", "a × b ÷ c ≠ d ≤ e ≥ f", []tokKind{
			tokIdent, tokMul, tokIdent, tokDiv, tokIdent, tokNe, tokIdent, tokLe, tokIdent, tokGe, tokIdent, tokEOF}},
		{"ascii operators", "a * b / c != d <= e >= f <> g", []tokKind{
			tokIdent, tokMul, tokIdent, tokDiv, tokIdent, tokNe, tokIdent, tokLe, tokIdent, tokGe, tokIdent, tokNe, tokIdent, tokEOF}},
		{"marker", "○integer: f()", []tokKind{tokMarker, tokIdent, tokColon, tokIdent, tokLParen, tokRParen, tokEOF}},
		{"real and string", `3.25 "hi"`, []tokKind{tokReal, tokString, tokEOF}},
		{"comments dropped", "x /* note\nmore */ // tail\ny", []tokKind{tokIdent, tokNewline, tokIdent, tokEOF}},
		{"blank lines collapse", "x\n\n\ny", []tokKind{tokIdent, tokNewline, tokIdent, tokEOF}},
		{"newlines inside brackets dropped", "f(1,\n2)\n{1,\n2}", []tokKind{
			tokIdent, tokLParen, tokInt, tokComma, tokInt, tokRParen, tokNewline,
			tokLBrace, tokInt, tokComma, tokInt, tokRBrace, tokEOF}},
		{"bitwise", "a & b | c ^ d << e >> f <- g", []tokKind{tokIdent, tokBitAnd, tokIdent, tokBitOr, tokIdent, tokBitXor, tokIdent,
			tokShl, tokIdent, tokShr, tokIdent, tokAssign, tokIdent, tokEOF}},
		{"8-bit type", "8-bit: x ← 8-1", []tokKind{tokIdent, tokColon, tokIdent, tokAssign, tokInt, tokMinus, tokInt, tokEOF}},
		{"superscripts", "x² + 10⁻⁷ × yᵏ", []tokKind{tokIdent, tokSup, tokPlus, tokInt, tokSup, tokMul, tokIdent, tokSup, tokEOF}},
		{"assignment continues on next line", "integer: a\n    ← 1", []tokKind{tokIdent, tokColon, tokIdent, tokAssign, tokInt, tokEOF}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			toks, _, err := lex(tt.src)
			require.NoError(t, err)
			assert.Equal(t, tt.want, kinds(toks))
		})
	}
}

func TestLexPositionsAndText(t *testing.T) {
	toks, _, err := lex("a\n  bb ← \"x y\"")
	require.NoError(t, err)
	require.Len(t, toks, 6)
	assert.Equal(t, token{kind: tokIdent, text: "bb", line: 2, col: 3}, toks[2])
	assert.Equal(t, "x y", toks[4].text)
}

func TestLexErrors(t *testing.T) {
	tests := []struct {
		name, src, want string
	}{
		{"unterminated string", "x ← \"abc\ny", "line 1: unterminated string literal"},
		{"unterminated comment", "x\n/* abc", "line 2: unterminated /* comment"},
		{"unknown character", "x ← 1 @ 2", "line 1: unexpected character '@'"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := lex(tt.src)
			require.Error(t, err)
			assert.Equal(t, tt.want, err.Error())
		})
	}
}
