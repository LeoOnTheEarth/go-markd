package blocknodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

func NewDocumentNode() *ast.Node {
	n := ast.NewBlockNode(0, Document)
	n.SetLineNumber(1)

	return n
}
