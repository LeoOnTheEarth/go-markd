package blockparsers

import (
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type CodeStartParser struct {
}

func NewCodeStartParser() *CodeStartParser {
	return &CodeStartParser{}
}

func (p *CodeStartParser) Start(cursor *common.LineCursor, ctx *Context) []ContinueParser {
	if ctx.ContinueParserList().Last().Node().Is(blocknodes.Paragraph) {
		return nil
	}

	if cursor.Indent() >= 4 {
		cursor.AdvanceSpaces(4)

		return []ContinueParser{NewCodeContinueParser()}
	}

	return nil
}

func (p *CodeStartParser) BeforeAddNode(continueParser ContinueParser, ctx *Context) {
}

type CodeContinueParser struct {
	node  *ast.Node
	lines []string
}

func NewCodeContinueParser() *CodeContinueParser {
	return &CodeContinueParser{
		node:  blocknodes.NewIndentedCodeNode(),
		lines: []string{},
	}
}

func (p *CodeContinueParser) Node() *ast.Node {
	return p.node
}

func (p *CodeContinueParser) IsContainer() bool {
	return false
}

func (p *CodeContinueParser) CanAddLazyContinuationLine() bool {
	return false
}

func (p *CodeContinueParser) ShouldParseInlineNodes() bool {
	return false
}

func (p *CodeContinueParser) Continue(cursor *common.LineCursor, ctx *Context) ContinueType {
	if cursor.Indent() >= 4 || cursor.IsBlank() {
		cursor.AdvanceSpaces(4)

		return Continue
	}

	return Discontinue
}

func (p *CodeContinueParser) AddLine(line string) {
	p.lines = append(p.lines, line)
}

func (p *CodeContinueParser) CanAddNode(node *ast.Node) bool {
	return false
}

func (p *CodeContinueParser) Close(ctx *Context) {
	lastIndex := len(p.lines) - 1

	for lastIndex >= 0 {
		if strings.TrimSpace(p.lines[lastIndex]) != "" {
			p.node.Text = strings.Join(p.lines[:lastIndex+1], "\n")
			break
		}
		lastIndex--
	}
}

func (p *CodeContinueParser) ParseInlineNodes(mainInlineParser inlineparsers.MainInlineParserInterface) {
}
