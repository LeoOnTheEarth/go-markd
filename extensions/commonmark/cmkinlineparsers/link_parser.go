package cmkinlineparsers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkdelimiters"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/helpers"
	"github.com/LeoOnTheEarth/go-markd/parsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type LinkParser struct {
	mainDelimiterParser *parsers.MainDelimiterParser
}

func NewLinkParser(mainDelimiterParser *parsers.MainDelimiterParser) *LinkParser {
	return &LinkParser{
		mainDelimiterParser: mainDelimiterParser,
	}
}

func (p *LinkParser) Parse(cursor *common.Cursor, ctx *inlineparsers.Context) (newNode *ast.Node) {
	mark := cursor.Current()

	if mark == '[' {
		newNode = inlinenodes.NewTextNode("[")
		newNode.Mark = mark
		ctx.DelimiterStack().Push(ast.NewDelimiter(
			cmkdelimiters.LinkOpener,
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

		return newNode
	} else if mark == ']' {
		opener := ctx.DelimiterStack().Find('[', nil)
		if opener == nil || opener.Code != cmkdelimiters.LinkOpener {
			return nil
		}

		for _, node := range opener.InlineNode.NextSiblings() {
			if node.Code == cmkinlinenodes.Link {
				ctx.DelimiterStack().Detach(opener)
				return inlinenodes.NewTextNode("]")
			}
		}

		linkText := cursor.Slice(opener.CharIndex+1, cursor.Index())

		return parseLink(cursor, ctx, opener, linkText, p.mainDelimiterParser, func(destination, title string) *ast.Node {
			return cmkinlinenodes.NewLinkNode(destination, title)
		})
	}

	return nil
}

func parseLink(cursor *common.Cursor, ctx *inlineparsers.Context, opener *ast.Delimiter, linkText string, mainDelimiterParser *parsers.MainDelimiterParser, nodeMaker func(destination, title string) *ast.Node) (newNode *ast.Node) {
	switch cursor.Peek(1) {
	case '(':
		if ok, destination, title := parseLinkWithLeftParenthesis(cursor); ok {
			newNode = nodeMaker(destination, title)
		} else {
			newNode = newLinkNodeByLinkReferenceDefinition(ctx, linkText, nodeMaker)
		}
	case '[':
		if ok, isValidLinkLabel, destination, title := parseLinkWithLeftSquareBracket(cursor, ctx, linkText); ok {
			newNode = nodeMaker(destination, title)
		} else if !isValidLinkLabel {
			newNode = newLinkNodeByLinkReferenceDefinition(ctx, linkText, nodeMaker)
		}
	default:
		newNode = newLinkNodeByLinkReferenceDefinition(ctx, linkText, nodeMaker)
	}

	if newNode == nil {
		ctx.DelimiterStack().Detach(opener)
		return nil
	}

	mainDelimiterParser.Parse(opener.Top, ctx.DelimiterStack())

	for _, next := range opener.InlineNode.NextSiblings() {
		newNode.AddChild(next)
	}
	opener.InlineNode.Detach()
	ctx.DelimiterStack().Detach(opener)

	return newNode
}

// cursor.content is start with "]("
func parseLinkWithLeftParenthesis(cursor *common.Cursor) (ok bool, destination, title string) {
	text := cursor.Tail()
	endIndex := 2

	if ok, destination, endIndex = helpers.ParseLinkDestination(text, 2, true); !ok {
		return false, "", ""
	}

	for _, c := range text[endIndex:] {
		if helpers.IsNotSpace(c) {
			if c == ')' {
				cursor.AdvanceTo(cursor.Index() + endIndex)
				return true, destination, ""
			}
			break
		}
		endIndex++
	}

	if ok, title, endIndex = helpers.ParseLinkTitle(text, endIndex); !ok {
		return false, destination, ""
	}

	for _, c := range text[endIndex:] {
		if helpers.IsNotSpace(c) {
			if c == ')' {
				cursor.AdvanceTo(cursor.Index() + endIndex)
				return true, destination, title
			}
			break
		}
		endIndex++
	}

	return false, destination, title
}

// cursor.content is start with "]["
func parseLinkWithLeftSquareBracket(cursor *common.Cursor, ctx *inlineparsers.Context, linkLabel string) (ok, isValidLinkLabel bool, destination, title string) {
	endIndex := 2

	if cursor.Peek(2) != ']' {
		if ok, linkLabel, endIndex = helpers.ParseLinkLabel(cursor.Tail(), 1); !ok {
			return false, false, "", ""
		}
		endIndex--
	}

	if link := ctx.LinkReferenceDefinitionMap().Get(linkLabel); link != nil {
		cursor.AdvanceTo(cursor.Index() + endIndex)
		return true, true, link.Destination, link.Title
	}

	return false, true, "", ""
}

func newLinkNodeByLinkReferenceDefinition(ctx *inlineparsers.Context, linkLabel string, nodeMaker func(destination, title string) *ast.Node) *ast.Node {
	if link := ctx.LinkReferenceDefinitionMap().Get(linkLabel); link != nil {
		return nodeMaker(link.Destination, link.Title)
	}
	return nil
}
