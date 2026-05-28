package cmkinlinenodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

func NewEmphasisNode(mark rune) *ast.Node {
	return ast.NewInlineNode(mark, Emphasis, "")
}
