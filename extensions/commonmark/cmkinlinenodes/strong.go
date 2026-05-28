package cmkinlinenodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

func NewStrongNode(mark rune) *ast.Node {
	return ast.NewInlineNode(mark, Strong, "")
}
