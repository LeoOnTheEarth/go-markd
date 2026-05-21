package blockparsers

import (
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/helpers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type ParagraphContinueParser struct {
	node  *ast.Node
	lines []string
}

func NewParagraphContinueParser() *ParagraphContinueParser {
	return &ParagraphContinueParser{
		node:  blocknodes.NewParagraphNode(),
		lines: []string{},
	}
}

func (p *ParagraphContinueParser) Node() *ast.Node {
	return p.node
}

func (p *ParagraphContinueParser) IsContainer() bool {
	return false
}

func (p *ParagraphContinueParser) CanAddLazyContinuationLine() bool {
	return true
}

func (p *ParagraphContinueParser) ShouldParseInlineNodes() bool {
	return len(p.lines) > 0
}

func (p *ParagraphContinueParser) Continue(cursor *common.LineCursor, ctx *Context) ContinueType {
	if cursor.IsBlank() {
		return Discontinue
	}
	return Continue
}

func (p *ParagraphContinueParser) AddLine(line string) {
	if line != "" {
		line = strings.TrimLeft(line, " \t")
		p.lines = append(p.lines, line)
	}
}

func (p *ParagraphContinueParser) PopLine() string {
	if len(p.lines) > 0 {
		line := p.lines[len(p.lines)-1]
		p.lines = p.lines[:len(p.lines)-1]
		p.node.EndLineNumber--
		return line
	}
	return ""
}

func (p *ParagraphContinueParser) LastLine() string {
	if len(p.lines) > 0 {
		return p.lines[len(p.lines)-1]
	}
	return ""
}

func (p *ParagraphContinueParser) CanAddNode(node *ast.Node) bool {
	return false
}

func (p *ParagraphContinueParser) Close(ctx *Context) {
	if len(p.lines) == 0 {
		p.Node().Detach()
		p.lines = []string{}
		return
	}

	content := p.InlineContent()
	links, endIndex := helpers.ParseLinkReferenceDefinitions(content)

	for _, link := range links {
		ctx.LinkReferenceDefinitionMap().Add(link)
	}

	if endIndex == len(content) {
		p.Node().Detach()
		p.lines = []string{}
	} else if endIndex > 0 {
		p.lines = strings.Split(content[endIndex:], "\n")
	}
}

func (p *ParagraphContinueParser) ParseInlineNodes(mainInlineParser inlineparsers.MainInlineParserInterface) {
	mainInlineParser.Parse(p.InlineContent(), p.node)
}

func (p *ParagraphContinueParser) InlineContent() string {
	return strings.Join(p.lines, "\n")
}
