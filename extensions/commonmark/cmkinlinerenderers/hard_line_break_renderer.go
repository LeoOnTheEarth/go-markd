package cmkinlinerenderers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

type HardLineBreakRenderer struct {
}

func NewHardLineBreakRenderer() *HardLineBreakRenderer {
	return &HardLineBreakRenderer{}
}

func (r *HardLineBreakRenderer) Render(node *ast.Node) string {
	return "<br />\n"
}
