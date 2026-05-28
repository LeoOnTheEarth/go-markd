package inlinerenderers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/helpers"
)

type TextRenderer struct {
}

func NewTextRenderer() *TextRenderer {
	return &TextRenderer{}
}

func (r *TextRenderer) Render(node *ast.Node) string {
	return helpers.EscapeHtmlString(node.Text)
}
