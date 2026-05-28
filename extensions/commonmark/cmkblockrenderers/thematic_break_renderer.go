package cmkblockrenderers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/renderers"
)

type ThematicBreakRenderer struct {
	mainRenderer *renderers.MainRenderer
}

func NewThematicBreakRenderer() *ThematicBreakRenderer {
	return &ThematicBreakRenderer{}
}

func (r *ThematicBreakRenderer) Render(node *ast.Node) string {
	return "<hr />"
}
