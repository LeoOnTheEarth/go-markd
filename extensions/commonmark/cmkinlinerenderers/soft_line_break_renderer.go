package cmkinlinerenderers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

type SoftLineBreakRenderer struct {
}

func NewSoftLineBreakRenderer() *SoftLineBreakRenderer {
	return &SoftLineBreakRenderer{}
}

func (r *SoftLineBreakRenderer) Render(node *ast.Node) string {
	return "\n"
}
