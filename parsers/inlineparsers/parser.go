package inlineparsers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
)

type InlineParser interface {
	Parse(cursor *common.Cursor, ctx *Context) *ast.Node
}

type MainInlineParserInterface interface {
	Parse(content string, parent *ast.Node)
}

type TestMainInlineParser struct {
}

func (p *TestMainInlineParser) Parse(content string, parent *ast.Node) {
	parent.AddChild(inlinenodes.NewTextNode(content))
}
