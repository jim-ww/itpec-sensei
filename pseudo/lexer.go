package pseudo

import (
	"fmt"
	"strings"
	"unicode"
)

// tokKind classifies a token. Words (keywords, identifiers, and the
// natural-language phrases exams use) are all tokIdent; the parser decides
// what a word means from context.
type tokKind int

const (
	tokEOF tokKind = iota
	tokNewline
	tokIdent
	tokInt
	tokReal
	tokString
	tokMarker // ○, starts a function/procedure definition
	tokAssign // ← or <-
	tokPlus
	tokMinus
	tokMul // × or *
	tokDiv // ÷ or /
	tokEq  // =
	tokNe  // ≠ != <>
	tokLt
	tokLe // ≤ <=
	tokGt
	tokGe // ≥ >=
	tokLParen
	tokRParen
	tokLBracket
	tokRBracket
	tokLBrace
	tokRBrace
	tokComma
	tokColon
	tokDot
	tokBitAnd // &
	tokBitOr  // |
	tokBitXor // ^
	tokShl    // <<
	tokShr    // >>
	tokSup    // superscript such as ² or ⁻⁷; text holds the plain form ("2", "-7")
)

var tokNames = map[tokKind]string{
	tokEOF: "end of file", tokNewline: "end of line", tokIdent: "word", tokInt: "integer",
	tokReal: "real", tokString: "string", tokMarker: "○", tokAssign: "←", tokPlus: "+",
	tokMinus: "-", tokMul: "×", tokDiv: "÷", tokEq: "=", tokNe: "≠", tokLt: "<", tokLe: "≤",
	tokGt: ">", tokGe: "≥", tokLParen: "(", tokRParen: ")", tokLBracket: "[", tokRBracket: "]",
	tokLBrace: "{", tokRBrace: "}", tokComma: ",", tokColon: ":", tokDot: ".",
	tokBitAnd: "&", tokBitOr: "|", tokBitXor: "^", tokShl: "<<", tokShr: ">>", tokSup: "superscript",
}

func (k tokKind) String() string { return tokNames[k] }

type token struct {
	kind tokKind
	text string // source text; for strings, the unquoted contents
	line int    // 1-based
	col  int    // 1-based, in runes
}

func (t token) String() string {
	switch t.kind {
	case tokIdent, tokInt, tokReal:
		return fmt.Sprintf("%q", t.text)
	case tokString:
		return fmt.Sprintf("string %q", t.text)
	}
	return t.kind.String()
}

// symbols maps operator spellings (Unicode exam notation and ASCII
// fallbacks) to token kinds. Longer spellings are tried first.
var symbols = []struct {
	text string
	kind tokKind
}{
	{"<<", tokShl}, {">>", tokShr}, {"&", tokBitAnd}, {"|", tokBitOr}, {"^", tokBitXor},
	{"<-", tokAssign}, {"<=", tokLe}, {">=", tokGe}, {"!=", tokNe}, {"<>", tokNe},
	{"←", tokAssign}, {"⟵", tokAssign}, {"≠", tokNe}, {"≤", tokLe}, {"≥", tokGe},
	{"×", tokMul}, {"*", tokMul}, {"÷", tokDiv}, {"/", tokDiv},
	{"+", tokPlus}, {"-", tokMinus}, {"−", tokMinus}, {"–", tokMinus},
	{"=", tokEq}, {"<", tokLt}, {">", tokGt},
	{"(", tokLParen}, {")", tokRParen}, {"[", tokLBracket}, {"]", tokRBracket},
	{"{", tokLBrace}, {"}", tokRBrace}, {",", tokComma}, {":", tokColon}, {".", tokDot},
	{"○", tokMarker}, {"〇", tokMarker}, {"◯", tokMarker},
}

// superscripts maps superscript characters, used for powers such as x² or
// 10⁻⁷, to their plain form.
var superscripts = map[rune]rune{
	'⁰': '0', '¹': '1', '²': '2', '³': '3', '⁴': '4', '⁵': '5', '⁶': '6', '⁷': '7', '⁸': '8', '⁹': '9',
	'⁻': '-', '⁺': '+', 'ⁿ': 'n', 'ⁱ': 'i', 'ᵏ': 'k', 'ʲ': 'j', 'ˣ': 'x', '⁽': '(', '⁾': ')',
}

func isWordRune(r rune) bool {
	return (unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_') && !isSuperscript(r)
}

func isSuperscript(r rune) bool {
	_, ok := superscripts[r]
	return ok
}

// lex splits src into tokens and returns the text of each line's // comment
// by line number (comments mark loops: "for (…)  // α"). Newlines inside
// (), [] and {} are dropped so long argument lists and array literals may
// span lines, and a newline directly followed by ← is dropped so an
// initializer may continue on the next line, as exam programs sometimes do.
func lex(src string) ([]token, map[int]string, error) {
	l := &lexer{src: []rune(src), line: 1, col: 1, comments: map[int]string{}}
	var toks []token
	depth := 0
	for {
		t, err := l.next()
		if err != nil {
			return nil, nil, err
		}
		switch t.kind {
		case tokLParen, tokLBracket, tokLBrace:
			depth++
		case tokRParen, tokRBracket, tokRBrace:
			if depth > 0 {
				depth--
			}
		case tokNewline:
			if depth > 0 || len(toks) == 0 || toks[len(toks)-1].kind == tokNewline {
				continue
			}
		case tokAssign:
			if n := len(toks); n > 0 && toks[n-1].kind == tokNewline {
				toks = toks[:n-1]
			}
		}
		toks = append(toks, t)
		if t.kind == tokEOF {
			return toks, l.comments, nil
		}
	}
}

type lexer struct {
	src       []rune
	pos       int
	line, col int
	comments  map[int]string
}

func (l *lexer) peek(off int) rune {
	if l.pos+off < len(l.src) {
		return l.src[l.pos+off]
	}
	return 0
}

func (l *lexer) advance() rune {
	r := l.src[l.pos]
	l.pos++
	if r == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return r
}

func (l *lexer) hasPrefix(s string) bool {
	rs := []rune(s)
	if l.pos+len(rs) > len(l.src) {
		return false
	}
	for i, r := range rs {
		if l.src[l.pos+i] != r {
			return false
		}
	}
	return true
}

func (l *lexer) errorf(format string, args ...any) error {
	return &Error{Line: l.line, Msg: fmt.Sprintf(format, args...)}
}

func (l *lexer) next() (token, error) {
	// skip blanks and comments
	for l.pos < len(l.src) {
		r := l.peek(0)
		switch {
		case r == '\n':
			t := token{kind: tokNewline, line: l.line, col: l.col}
			l.advance()
			return t, nil
		case unicode.IsSpace(r):
			l.advance()
		case l.hasPrefix("//"):
			line, start := l.line, l.pos+2
			for l.pos < len(l.src) && l.peek(0) != '\n' {
				l.advance()
			}
			l.comments[line] = strings.TrimSpace(string(l.src[start:l.pos]))
		case l.hasPrefix("/*"):
			start := l.line
			l.advance()
			l.advance()
			for !l.hasPrefix("*/") {
				if l.pos >= len(l.src) {
					return token{}, &Error{Line: start, Msg: "unterminated /* comment"}
				}
				l.advance()
			}
			l.advance()
			l.advance()
		default:
			goto tok
		}
	}
	return token{kind: tokEOF, line: l.line, col: l.col}, nil

tok:
	t := token{line: l.line, col: l.col}
	r := l.peek(0)
	switch {
	case isSuperscript(r):
		var sb strings.Builder
		for isSuperscript(l.peek(0)) {
			sb.WriteRune(superscripts[l.advance()])
		}
		t.kind, t.text = tokSup, sb.String()
	case r == '∞':
		l.advance()
		t.kind, t.text = tokIdent, "∞"
	case unicode.IsLetter(r) || r == '_':
		var sb strings.Builder
		for p := l.peek(0); isWordRune(p); p = l.peek(0) {
			sb.WriteRune(l.advance())
		}
		t.kind, t.text = tokIdent, sb.String()
	case l.hasPrefix("8-bit") && !isWordRune(l.peek(5)):
		// the 8-bit type, also written bit8
		for range 5 {
			l.advance()
		}
		t.kind, t.text = tokIdent, "bit8"
	case unicode.IsDigit(r):
		var sb strings.Builder
		t.kind = tokInt
		for unicode.IsDigit(l.peek(0)) {
			sb.WriteRune(l.advance())
		}
		if l.peek(0) == '.' && unicode.IsDigit(l.peek(1)) {
			t.kind = tokReal
			sb.WriteRune(l.advance())
			for unicode.IsDigit(l.peek(0)) {
				sb.WriteRune(l.advance())
			}
		}
		t.text = sb.String()
	case r == '"' || r == '\'' || r == '“' || r == '‘':
		closing := map[rune]rune{'"': '"', '\'': '\'', '“': '”', '‘': '’'}[r]
		l.advance()
		var sb strings.Builder
		for l.peek(0) != closing {
			if l.pos >= len(l.src) || l.peek(0) == '\n' {
				return token{}, l.errorf("unterminated string literal")
			}
			sb.WriteRune(l.advance())
		}
		l.advance()
		t.kind, t.text = tokString, sb.String()
	default:
		for _, s := range symbols {
			if l.hasPrefix(s.text) {
				for range []rune(s.text) {
					l.advance()
				}
				t.kind, t.text = s.kind, s.text
				return t, nil
			}
		}
		return token{}, l.errorf("unexpected character %q", r)
	}
	return t, nil
}
