package cmkinlinenodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

func NewHardLineBreakNode() *ast.Node {
	return ast.NewInlineNode('\n', HardLineBreak, "")
}
