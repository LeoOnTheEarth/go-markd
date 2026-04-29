package blocknodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

func NewIndentedCodeNode() *ast.Node {
	return ast.NewBlockNode(0, IndentedCode)
}
