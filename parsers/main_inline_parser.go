package parsers

import (
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type MainInlineParser struct {
	mainDelimiterParser        *MainDelimiterParser
	inlineParserProvider       *inlineparsers.InlineParserProvider
	linkReferenceDefinitionMap *common.LinkReferenceDefinitionMap
}

type MainInlineParserFactory struct {
	mainDelimiterParser  *MainDelimiterParser
	inlineParserProvider *inlineparsers.InlineParserProvider
}

func NewMainInlineParser(
	mainDelimiterParser *MainDelimiterParser,
	inlineParserProvider *inlineparsers.InlineParserProvider,
	linkReferenceDefinitionMap *common.LinkReferenceDefinitionMap,
) *MainInlineParser {
	return &MainInlineParser{
		mainDelimiterParser:        mainDelimiterParser,
		inlineParserProvider:       inlineParserProvider,
		linkReferenceDefinitionMap: linkReferenceDefinitionMap,
	}
}

func NewMainInlineParserFactory(mainDelimiterParser *MainDelimiterParser, inlineParserProvider *inlineparsers.InlineParserProvider) *MainInlineParserFactory {
	return &MainInlineParserFactory{
		mainDelimiterParser:  mainDelimiterParser,
		inlineParserProvider: inlineParserProvider,
	}
}

func (p *MainInlineParser) Parse(content string, parent *ast.Node) {
	cursor := common.NewCursor(content)

	if cursor.Current() == 0 {
		return
	}

	ctx := inlineparsers.NewContext(parent, p.linkReferenceDefinitionMap)

	for {
		if newNode := p.parseInlineNode(cursor, ctx); newNode != nil {
			parent.AddChild(newNode)
		}

		if cursor.Advance(1) == 0 {
			break
		}
	}

	p.addLastTextNode(ctx.PlainText(), parent)

	p.mainDelimiterParser.Parse(ctx.DelimiterStack().Bottom(), ctx.DelimiterStack())
}

func (p *MainInlineParser) parseInlineNode(cursor *common.Cursor, ctx *inlineparsers.Context) *ast.Node {
	for index, parser := range p.inlineParserProvider.Find(cursor.Current()) {
		if index == 0 {
			p.addLastTextNode(ctx.PlainText(), ctx.ParentNode())
		}

		clonedCursor := cursor.Clone()
		if newNode := parser.Parse(clonedCursor, ctx); newNode != nil {
			cursor.Sync(clonedCursor)
			return newNode
		}
	}

	ctx.PlainText().WriteRune(cursor.Current())

	return nil
}

func (p *MainInlineParser) addLastTextNode(sb *strings.Builder, parent *ast.Node) {
	if sb.Len() > 0 {
		parent.AddChild(inlinenodes.NewTextNode(sb.String()))
		sb.Reset()
	}
}

func (f *MainInlineParserFactory) Make(linkReferenceDefinitionMap *common.LinkReferenceDefinitionMap) *MainInlineParser {
	return NewMainInlineParser(
		f.mainDelimiterParser,
		f.inlineParserProvider,
		linkReferenceDefinitionMap,
	)
}
