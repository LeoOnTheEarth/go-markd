package cmkinlineparsers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkdelimiters"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/parsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type ImageParser struct {
	mainDelimiterParser *parsers.MainDelimiterParser
}

func NewImageParser(mainDelimiterParser *parsers.MainDelimiterParser) *ImageParser {
	return &ImageParser{
		mainDelimiterParser: mainDelimiterParser,
	}
}

func (p *ImageParser) Parse(cursor *common.Cursor, ctx *inlineparsers.Context) (newNode *ast.Node) {
	mark := cursor.Current()

	if mark == '!' && cursor.Peek(1) == '[' {
		newNode = inlinenodes.NewTextNode("![")
		newNode.Mark = mark
		ctx.DelimiterStack().Push(ast.NewDelimiter(
			cmkdelimiters.ImageOpener,
			'[',
			1,
			true,
			false,
			false,
			false,
			0,
			0,
			cursor.Index(),
			newNode,
		))

		cursor.Advance(1)

		return newNode
	} else if mark == ']' {
		opener := ctx.DelimiterStack().Find('[', nil)
		if opener == nil || opener.Code != cmkdelimiters.ImageOpener {
			return nil
		}

		linkText := cursor.Slice(opener.CharIndex+2, cursor.Index())

		return parseLink(cursor, ctx, opener, linkText, p.mainDelimiterParser, func(destination, title string) *ast.Node {
			return cmkinlinenodes.NewImageNode(destination, title)
		})
	}

	return nil
}
