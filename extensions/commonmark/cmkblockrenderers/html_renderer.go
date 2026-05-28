package cmkblockrenderers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

type HtmlRenderer struct {
}

func NewHtmlRenderer() *HtmlRenderer {
	return &HtmlRenderer{}
}

func (r *HtmlRenderer) Render(node *ast.Node) string {
	return node.Text
}
