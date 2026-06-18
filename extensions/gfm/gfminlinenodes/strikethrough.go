package gfminlinenodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

func NewStrikethroughNode() *ast.Node {
	return ast.NewInlineNode('~', Strikethrough, "")
}
