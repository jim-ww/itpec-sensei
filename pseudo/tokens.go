package pseudo

import "unicode"

// TokenKind classifies a Token for highlighting and comparison.
type TokenKind int

const (
	TokenOther    TokenKind = iota // a character the lexer doesn't know, such as a blank placeholder
	TokenKeyword                   // statement words and phrases: if, while, for, return, and, mod, …
	TokenType                      // integer, real, string, …, array
	TokenIdent                     // variable, function and class names
	TokenNumber                    // integer and real literals, superscript powers
	TokenString                    // string and character literals, with their quotes
	TokenOperator                  // ← + - × ÷ = ≠ ( ) [ ] { } , : . & | ^ << >>
	TokenMarker                    // ○ starting a definition
	TokenComment                   // // and /* */ comments
)

// Token is one lexical element of a program. Start and End are offsets
// in runes into the source, End exclusive.
type Token struct {
	Kind       TokenKind
	Text       string // the source text
	Line       int    // 1-based
	Start, End int
}

// keywordWords are words that act as notation rather than names.
var keywordWords = map[string]bool{
	"increase": true, "increases": true, "decrease": true, "decreases": true, "from": true,
	"to": true, "by": true, "each": true, "in": true, "exit": true, "block": true, "marked": true,
	"break": true, "continue": true, "append": true, "prepend": true, "add": true, "swap": true,
	"extends": true, "super": true, "elements": true, "comprising": true, "zeros": true,
	"exists": true, "equal": true,
}

// Tokens splits src into tokens, including comments. It never fails:
// characters the lexer rejects, such as an unterminated string or a
// placeholder like ⟦A⟧, become TokenOther, one rune each. Whitespace is
// not returned.
func Tokens(src string) []Token {
	l := &lexer{src: []rune(src), line: 1, col: 1, comments: map[int]string{}}
	var toks []Token
	emit := func(kind TokenKind, start, line int) {
		toks = append(toks, Token{Kind: kind, Text: string(l.src[start:l.pos]), Line: line, Start: start, End: l.pos})
	}
	for {
		for l.pos < len(l.src) && unicode.IsSpace(l.peek(0)) {
			l.advance()
		}
		if l.pos >= len(l.src) {
			return toks
		}
		start, line, col := l.pos, l.line, l.col
		switch {
		case l.hasPrefix("//"):
			for l.pos < len(l.src) && l.peek(0) != '\n' {
				l.advance()
			}
			emit(TokenComment, start, line)
			continue
		case l.hasPrefix("/*"):
			for l.pos < len(l.src) && !l.hasPrefix("*/") {
				l.advance()
			}
			for i := 0; i < 2 && l.pos < len(l.src); i++ {
				l.advance()
			}
			emit(TokenComment, start, line)
			continue
		}
		t, err := l.next()
		if err != nil {
			l.pos, l.line, l.col = start, line, col
			l.advance()
			emit(TokenOther, start, line)
			continue
		}
		emit(tokenKind(t), start, line)
	}
}

func tokenKind(t token) TokenKind {
	switch t.kind {
	case tokIdent:
		switch {
		case reserved[t.text] || keywordWords[t.text]:
			return TokenKeyword
		case builtinTypes[t.text] || t.text == "array":
			return TokenType
		}
		return TokenIdent
	case tokInt, tokReal, tokSup:
		return TokenNumber
	case tokString:
		return TokenString
	case tokMarker:
		return TokenMarker
	}
	return TokenOperator
}
