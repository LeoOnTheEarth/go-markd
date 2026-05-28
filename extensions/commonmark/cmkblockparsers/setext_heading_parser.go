package cmkblockparsers

import (
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/blockparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type SetextHeadingStartParser struct {
}

func NewSetextHeadingStartParser() *SetextHeadingStartParser {
	return &SetextHeadingStartParser{}
}

func (p *SetextHeadingStartParser) Start(cursor *common.LineCursor, ctx *blockparsers.Context) []blockparsers.ContinueParser {
	if !ctx.ContinueParserList().CurrentContinuable().Node().Is(blocknodes.Paragraph) || (cursor.Mark() != '=' && cursor.Mark() != '-') {
		return nil
	}

	level := 1
	repeated := true
	mark := cursor.Mark()

	cursor.AdvanceToNextMark()

	for _, c := range cursor.Tail() {
		if c != mark {
			repeated = false
		}
		if repeated == false && c != ' ' && c != '\t' {
			return nil
		}
	}

	if mark == '-' {
		level = 2
	}

	cursor.AdvanceToEnd()

	paragraphContinueParser := ctx.ContinueParserList().CurrentContinuable()
	paragraphContinueParser.Node().Detach()
	ctx.ContinueParserList().CloseLast(ctx)

	content := strings.TrimSpace(paragraphContinueParser.(*blockparsers.ParagraphContinueParser).InlineContent())

	if content == "" {
		return nil
	}

	return []blockparsers.ContinueParser{
		NewSetextHeadingContinueParser(mark, level, content),
	}
}

func (p *SetextHeadingStartParser) BeforeAddNode(continueParser blockparsers.ContinueParser, ctx *blockparsers.Context) {
}

type SetextHeadingContinueParser struct {
	node    *ast.Node
	content string
}

func NewSetextHeadingContinueParser(mark rune, level int, content string) *SetextHeadingContinueParser {
	return &SetextHeadingContinueParser{
		node:    cmkblocknodes.NewHeadingNode(mark, level),
		content: content,
	}
}

func (p *SetextHeadingContinueParser) Node() *ast.Node {
	return p.node
}

func (p *SetextHeadingContinueParser) IsContainer() bool {
	return false
}

func (p *SetextHeadingContinueParser) CanAddLazyContinuationLine() bool {
	return false
}

func (p *SetextHeadingContinueParser) ShouldParseInlineNodes() bool {
	return true
}

func (p *SetextHeadingContinueParser) Continue(cursor *common.LineCursor, ctx *blockparsers.Context) blockparsers.ContinueType {
	return blockparsers.Discontinue
}

func (p *SetextHeadingContinueParser) AddLine(line string) {
}

func (p *SetextHeadingContinueParser) CanAddNode(node *ast.Node) bool {
	return false
}

func (p *SetextHeadingContinueParser) Close(ctx *blockparsers.Context) {
}

func (p *SetextHeadingContinueParser) ParseInlineNodes(mainInlineParser inlineparsers.MainInlineParserInterface) {
	mainInlineParser.Parse(p.content, p.node)
}
