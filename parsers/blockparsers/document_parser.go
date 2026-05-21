package blockparsers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type DocumentContinueParser struct {
	node *ast.Node
}

func NewDocumentContinueParser() *DocumentContinueParser {
	return &DocumentContinueParser{node: blocknodes.NewDocumentNode()}
}

func (p *DocumentContinueParser) Node() *ast.Node {
	return p.node
}

func (p *DocumentContinueParser) IsContainer() bool {
	return true
}

func (p *DocumentContinueParser) CanAddLazyContinuationLine() bool {
	return false
}

func (p *DocumentContinueParser) ShouldParseInlineNodes() bool {
	return false
}

func (p *DocumentContinueParser) Continue(cursor *common.LineCursor, ctx *Context) ContinueType {
	return Continue
}

func (p *DocumentContinueParser) AddLine(line string) {
}

func (p *DocumentContinueParser) CanAddNode(node *ast.Node) bool {
	return true
}

func (p *DocumentContinueParser) Close(ctx *Context) {
	if p.node.LastChild != nil {
		p.node.SetLineNumber(p.node.LastChild.EndLineNumber)
	}
}

func (p *DocumentContinueParser) ParseInlineNodes(mainInlineParser inlineparsers.MainInlineParserInterface) {
}

type DocumentContinueParserMaker interface {
	New() ContinueParser
}

type DefaultDocumentContinueParserMaker struct {
}

func (m *DefaultDocumentContinueParserMaker) New() ContinueParser {
	return NewDocumentContinueParser()
}
