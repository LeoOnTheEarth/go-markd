package cmkblocknodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

func NewBlockquoteNode() *ast.Node {
	return ast.NewBlockNode('>', BlockQuote)
}
