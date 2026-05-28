package cmkblockrenderers

import (
	"fmt"
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/renderers"
)

type BlockQuoteRenderer struct {
	mainRenderer *renderers.MainRenderer
}

func NewBlockQuoteRenderer(mainRenderer *renderers.MainRenderer) *BlockQuoteRenderer {
	return &BlockQuoteRenderer{mainRenderer}
}

func (r *BlockQuoteRenderer) Render(node *ast.Node) string {
	sb := strings.Builder{}

	for _, child := range node.Children() {
		html := r.mainRenderer.Render(child)

		sb.WriteString(html)

		if len(html) > 0 {
			sb.WriteString("\n")
		}
	}

	return fmt.Sprintf("<blockquote>\n%s</blockquote>", sb.String())
}
