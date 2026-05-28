package blockrenderers

import (
	"fmt"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/helpers"
)

type IndentedCodeRenderer struct {
}

func NewIndentedCodeRenderer() *IndentedCodeRenderer {
	return &IndentedCodeRenderer{}
}

func (r *IndentedCodeRenderer) Render(node *ast.Node) string {
	return fmt.Sprintf("<pre><code>%s\n</code></pre>", helpers.EscapeHtmlString(node.Text))
}
