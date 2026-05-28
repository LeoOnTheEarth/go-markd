package cmkblockparsers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/blockparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type BlockquoteStartParser struct {
}

func NewBlockquoteStartParser() *BlockquoteStartParser {
	return &BlockquoteStartParser{}
}

func (p *BlockquoteStartParser) Start(cursor *common.LineCursor, ctx *blockparsers.Context) []blockparsers.ContinueParser {
	if cursor.Mark() == '>' {
		cursor.AdvanceToNextMark()
		cursor.Advance(1)
		cursor.AdvanceSpaces(1)

		return []blockparsers.ContinueParser{
			NewBlockquoteContinueParser(),
		}
	}

	return nil
}

func (p *BlockquoteStartParser) BeforeAddNode(continueParser blockparsers.ContinueParser, ctx *blockparsers.Context) {
}

type BlockquoteContinueParser struct {
	node *ast.Node
}

func NewBlockquoteContinueParser() *BlockquoteContinueParser {
	return &BlockquoteContinueParser{node: cmkblocknodes.NewBlockquoteNode()}
}

func (p *BlockquoteContinueParser) Node() *ast.Node {
	return p.node
}

func (p *BlockquoteContinueParser) IsContainer() bool {
	return true
}

func (p *BlockquoteContinueParser) CanAddLazyContinuationLine() bool {
	return false
}

func (p *BlockquoteContinueParser) ShouldParseInlineNodes() bool {
	return false
}

func (p *BlockquoteContinueParser) Continue(cursor *common.LineCursor, ctx *blockparsers.Context) blockparsers.ContinueType {
	if cursor.Mark() == '>' {
		cursor.AdvanceToNextMark()
		cursor.Advance(1)
		cursor.AdvanceSpaces(1)

		p.node.SetLineNumber(cursor.LineNumber())

		return blockparsers.Continue
	}

	return blockparsers.Discontinue
}

func (p *BlockquoteContinueParser) AddLine(line string) {
}

func (p *BlockquoteContinueParser) CanAddNode(node *ast.Node) bool {
	return true
}

func (p *BlockquoteContinueParser) Close(ctx *blockparsers.Context) {
}

func (p *BlockquoteContinueParser) ParseInlineNodes(mainInlineParser inlineparsers.MainInlineParserInterface) {
}
