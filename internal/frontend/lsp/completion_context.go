// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers for the downstream OpenSysML implementation.
package lsp

import (
	"github.com/Open-MBEE/OpenSysML/internal/syntax/lexer"
	"github.com/Open-MBEE/OpenSysML/internal/syntax/source"
)

// completionInComment follows native token boundaries, including unfinished
// blocks and line notes at EOF. The closing delimiter belongs to code at its end.
func completionInComment(content []byte, offset int) bool {
	scan := lexer.New(source.New("", content))
	for {
		token := scan.Next()
		if token.Kind == lexer.EOF || token.Span.Offset >= offset {
			return false
		}
		end := token.Span.End()
		if end < offset {
			continue
		}
		switch token.Kind {
		case lexer.RegularComment, lexer.MLNote, lexer.SLNote:
			return offset < end || token.Unterminated ||
				token.Kind == lexer.SLNote && content[end-1] != '\n' && content[end-1] != '\r'
		}
		return false
	}
}
