package cmkinlineparsers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/helpers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type BackslashEscapeParser struct {
}

func NewBackslashEscapeParser() *BackslashEscapeParser {
	return &BackslashEscapeParser{}
}

func (p *BackslashEscapeParser) Parse(cursor *common.Cursor, ctx *inlineparsers.Context) *ast.Node {
	char := cursor.Peek(1)

	if char == 0 {
		return nil
	}

	if char == '\n' {
		cursor.Advance(1)
		return cmkinlinenodes.NewHardLineBreakNode()
	}

	if helpers.IsPunctuation(char) {
		cursor.Advance(1)
		return inlinenodes.NewTextNode(string(char))
	}

	return nil
}
