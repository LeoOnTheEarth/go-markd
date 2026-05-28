package cmkinlinenodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

func NewSoftLineBreakNode() *ast.Node {
	return ast.NewInlineNode('\n', SoftLineBreak, "")
}
