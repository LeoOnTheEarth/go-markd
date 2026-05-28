package cmkinlinerenderers

import (
	"fmt"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/helpers"
)

type CodeSpanRenderer struct {
}

func NewCodeSpanRenderer() *CodeSpanRenderer {
	return &CodeSpanRenderer{}
}

func (r *CodeSpanRenderer) Render(node *ast.Node) string {
	return fmt.Sprintf("<code>%s</code>", helpers.EscapeHtmlString(node.Text))
}
