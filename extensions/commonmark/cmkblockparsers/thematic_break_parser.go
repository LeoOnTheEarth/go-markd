package cmkblockparsers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/blockparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type ThematicBreakStartParser struct {
}

func NewThematicBreakStartParser() *ThematicBreakStartParser {
	return &ThematicBreakStartParser{}
}

func (p *ThematicBreakStartParser) Start(cursor *common.LineCursor, ctx *blockparsers.Context) []blockparsers.ContinueParser {
	mark := cursor.Mark()

	if mark != '-' && mark != '_' && mark != '*' {
		return nil
	}

	count := 0

	cursor.AdvanceToNextMark()

	for _, c := range cursor.Tail() {
		if c == mark {
			count++
		} else if c == ' ' || c == '\t' {
			continue
		} else {
			return nil
		}
	}

	if count < 3 {
		return nil
	}

	cursor.AdvanceToEnd()

	return []blockparsers.ContinueParser{
		NewThematicBreakContinueParser(mark),
	}
}

func (p *ThematicBreakStartParser) BeforeAddNode(continueParser blockparsers.ContinueParser, ctx *blockparsers.Context) {
}

type ThematicBreakContinueParser struct {
	node *ast.Node
}

func NewThematicBreakContinueParser(mark rune) *ThematicBreakContinueParser {
	return &ThematicBreakContinueParser{node: cmkblocknodes.NewThematicBreakNode(mark)}
}

func (p *ThematicBreakContinueParser) Node() *ast.Node {
	return p.node
}

func (p *ThematicBreakContinueParser) IsContainer() bool {
	return false
}

func (p *ThematicBreakContinueParser) CanAddLazyContinuationLine() bool {
	return false
}

func (p *ThematicBreakContinueParser) ShouldParseInlineNodes() bool {
	return false
}

func (p *ThematicBreakContinueParser) Continue(cursor *common.LineCursor, ctx *blockparsers.Context) blockparsers.ContinueType {
	return blockparsers.Discontinue
}

func (p *ThematicBreakContinueParser) AddLine(line string) {
}

func (p *ThematicBreakContinueParser) CanAddNode(node *ast.Node) bool {
	return false
}

func (p *ThematicBreakContinueParser) Close(ctx *blockparsers.Context) {
}

func (p *ThematicBreakContinueParser) ParseInlineNodes(mainInlineParser inlineparsers.MainInlineParserInterface) {
}
