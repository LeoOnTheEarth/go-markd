package cmkblocknodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

func NewThematicBreakNode(mark rune) *ast.Node {
	return ast.NewBlockNode(mark, ThematicBreak)
}
