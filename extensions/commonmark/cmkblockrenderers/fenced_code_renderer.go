package cmkblockrenderers

import (
	"fmt"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/helpers"
)

type FencedCodeRenderer struct {
}

func NewFencedCodeRenderer() *FencedCodeRenderer {
	return &FencedCodeRenderer{}
}

func (r *FencedCodeRenderer) Render(node *ast.Node) string {
	data := node.Data.(*cmkblocknodes.FencedCodeData)

	if data.Language != "" {
		return fmt.Sprintf("<pre><code class=\"language-%s\">%s</code></pre>", data.Language, helpers.EscapeHtmlString(node.Text))
	}

	return fmt.Sprintf("<pre><code>%s</code></pre>", helpers.EscapeHtmlString(node.Text))
}
