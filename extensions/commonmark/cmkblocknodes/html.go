package cmkblocknodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

func NewHtmlNode() *ast.Node {
	return ast.NewBlockNode('<', HTML)
}
