package cmkinlinerenderers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

type RawHtmlRenderer struct {
}

func NewRawHtmlRenderer() *RawHtmlRenderer {
	return &RawHtmlRenderer{}
}

func (r *RawHtmlRenderer) Render(node *ast.Node) string {
	return node.Text
}
