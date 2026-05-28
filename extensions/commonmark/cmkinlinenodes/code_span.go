package cmkinlinenodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

func NewCodeSpanNode(text string) *ast.Node {
	return ast.NewInlineNode('`', CodeSpan, text)
}
