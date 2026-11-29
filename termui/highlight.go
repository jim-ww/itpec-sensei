package termui

import (
	"github.com/fatih/color"

	"github.com/jim-ww/itpec-sensei/pseudo"
)

// tokenStyles colors pseudocode tokens; identifiers and operators keep
// the terminal's default color.
var tokenStyles = map[pseudo.TokenKind][]color.Attribute{
	pseudo.TokenKeyword: {color.FgBlue, color.Bold},
	pseudo.TokenType:    {color.FgCyan},
	pseudo.TokenNumber:  {color.FgMagenta},
	pseudo.TokenString:  {color.FgGreen},
	pseudo.TokenComment: {color.FgHiBlack},
	pseudo.TokenMarker:  {color.FgYellow, color.Bold},
}

// highlightLine colors one line of pseudocode with the pseudo lexer.
func highlightLine(line string) []coloredSpan {
	var spans []coloredSpan
	for _, t := range pseudo.Tokens(line) {
		if attrs, ok := tokenStyles[t.Kind]; ok {
			spans = append(spans, coloredSpan{t.Start, t.End, attrs})
		}
	}
	return spans
}
