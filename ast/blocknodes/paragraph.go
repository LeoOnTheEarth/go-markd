package blocknodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

func NewParagraphNode() *ast.Node {
	return ast.NewBlockNode(0, Paragraph)
}
