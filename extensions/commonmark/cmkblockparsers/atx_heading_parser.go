package cmkblockparsers

import (
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/blockparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type AtxHeadingStartParser struct {
}

func NewAtxHeadingStartParser() *AtxHeadingStartParser {
	return &AtxHeadingStartParser{}
}

func (p *AtxHeadingStartParser) Start(cursor *common.LineCursor, ctx *blockparsers.Context) []blockparsers.ContinueParser {
	level := 1

	cursor.AdvanceToNextMark()
	cursor.Advance(1)

	for _, c := range cursor.Tail() {
		if c != '#' {
			if c != ' ' && c != '\t' {
				return nil
			}
			break
		}

		level++
	}

	if level > 6 {
		return nil
	}

	cursor.Advance(level - 1)

	for index, c := range cursor.Tail() {
		if c != ' ' && c != '\t' {
			cursor.Advance(index)
			break
		}
	}

	content := strings.TrimRight(cursor.Tail(), " \t")

	for endIndex := len(content) - 1; endIndex >= 0; endIndex-- {
		if content[endIndex] != '#' {
			if content[endIndex] == ' ' || content[endIndex] == '\t' {
				content = strings.TrimRight(content[:endIndex], " \t")
			}
			break
		} else if endIndex == 0 {
			content = ""
		}
	}

	cursor.AdvanceToEnd()

	return []blockparsers.ContinueParser{
		NewAtxHeadingContinueParser('#', level, content),
	}
}

func (p *AtxHeadingStartParser) BeforeAddNode(continueParser blockparsers.ContinueParser, ctx *blockparsers.Context) {
}

type AtxHeadingContinueParser struct {
	node    *ast.Node
	content string
}

func NewAtxHeadingContinueParser(mark rune, level int, content string) *AtxHeadingContinueParser {
	return &AtxHeadingContinueParser{
		node:    cmkblocknodes.NewHeadingNode(mark, level),
		content: content,
	}
}

func (p *AtxHeadingContinueParser) Node() *ast.Node {
	return p.node
}

func (p *AtxHeadingContinueParser) IsContainer() bool {
	return false
}

func (p *AtxHeadingContinueParser) CanAddLazyContinuationLine() bool {
	return false
}

func (p *AtxHeadingContinueParser) ShouldParseInlineNodes() bool {
	return true
}

func (p *AtxHeadingContinueParser) Continue(cursor *common.LineCursor, ctx *blockparsers.Context) blockparsers.ContinueType {
	return blockparsers.Discontinue
}

func (p *AtxHeadingContinueParser) AddLine(line string) {
}

func (p *AtxHeadingContinueParser) CanAddNode(node *ast.Node) bool {
	return false
}

func (p *AtxHeadingContinueParser) Close(ctx *blockparsers.Context) {
}

func (p *AtxHeadingContinueParser) ParseInlineNodes(mainInlineParser inlineparsers.MainInlineParserInterface) {
	mainInlineParser.Parse(p.content, p.node)
}
