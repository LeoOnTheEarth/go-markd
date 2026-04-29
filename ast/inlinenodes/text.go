package inlinenodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

func NewTextNode(text string) *ast.Node {
	return ast.NewInlineNode(0, Text, text)
}
