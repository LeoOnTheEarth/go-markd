package cmkblockparsers

import (
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/blockparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type FencedCodeStartParser struct {
}

func NewFencedCodeStartParser() *FencedCodeStartParser {
	return &FencedCodeStartParser{}
}

func (p *FencedCodeStartParser) Start(cursor *common.LineCursor, ctx *blockparsers.Context) []blockparsers.ContinueParser {
	mark := cursor.Mark()
	indent := cursor.Indent()

	cursor.AdvanceToNextMark()
	cursor.Advance(1)

	canStart, _, markCount, info := parseFenceCodeOpenCloseLine(cursor.Tail(), mark, 3)

	if canStart {
		cursor.AdvanceToEnd()
		return []blockparsers.ContinueParser{
			NewFencedCodeContinueParser(mark, info, indent, markCount),
		}
	}

	return nil
}

func (p *FencedCodeStartParser) BeforeAddNode(continueParser blockparsers.ContinueParser, ctx *blockparsers.Context) {
}

type FencedCodeContinueParser struct {
	node         *ast.Node
	indent       int
	minMarkCount int
	lines        []string
}

func NewFencedCodeContinueParser(mark rune, info string, indent, minMarkCount int) *FencedCodeContinueParser {
	return &FencedCodeContinueParser{
		node:         cmkblocknodes.NewFencedCodeNode(mark, info),
		indent:       indent,
		minMarkCount: minMarkCount,
		lines:        []string{},
	}
}

func (p *FencedCodeContinueParser) Node() *ast.Node {
	return p.node
}

func (p *FencedCodeContinueParser) IsContainer() bool {
	return false
}

func (p *FencedCodeContinueParser) CanAddLazyContinuationLine() bool {
	return false
}

func (p *FencedCodeContinueParser) ShouldParseInlineNodes() bool {
	return false
}

func (p *FencedCodeContinueParser) Continue(cursor *common.LineCursor, ctx *blockparsers.Context) blockparsers.ContinueType {
	if p.node.Mark == cursor.Mark() && cursor.Indent() < 4 {
		if _, canClose, _, _ := parseFenceCodeOpenCloseLine(cursor.Slice(cursor.MarkIndex()+1, cursor.Length()), cursor.Mark(), p.minMarkCount); canClose {
			return blockparsers.Close
		}
	}

	cursor.AdvanceSpaces(p.indent)

	return blockparsers.Continue
}

func (p *FencedCodeContinueParser) AddLine(line string) {
	p.lines = append(p.lines, line)
}

func (p *FencedCodeContinueParser) CanAddNode(node *ast.Node) bool {
	return false
}

func (p *FencedCodeContinueParser) Close(ctx *blockparsers.Context) {
	if len(p.lines) > 1 {
		p.lines = append(p.lines, "")
		p.node.Text = strings.Join(p.lines[1:], "\n")
	}
}

func (p *FencedCodeContinueParser) ParseInlineNodes(mainInlineParser inlineparsers.MainInlineParserInterface) {
}

// parseFenceCodeOpenCloseLine checks the line text can start or close a FencedCode block.
// The first non-space character of line text must be the same as mark character.
// Parameter `text` should be `cursor.content[cursor.MarkIndex+1:]` (skip the first mark character).
func parseFenceCodeOpenCloseLine(text string, mark rune, minMarkCount int) (canStart, canClose bool, markCount int, info string) {
	markCount = 1

	for i, c := range text {
		if c != mark {
			info = strings.TrimSpace(text[i:])
			break
		}
		markCount++
	}

	if markCount >= minMarkCount {
		canStart = true
		canClose = true
	}

	if len(info) > 0 {
		canClose = false

		if mark == '`' {
			for _, c := range info {
				if c == mark {
					canStart = false
					break
				}
			}
		}
	}

	return canStart, canClose, markCount, info
}
