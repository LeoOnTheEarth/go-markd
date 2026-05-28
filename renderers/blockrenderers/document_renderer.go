package blockrenderers

import (
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/renderers"
)

type DocumentRenderer struct {
	mainRenderer *renderers.MainRenderer
}

func NewDocumentRenderer(mainRenderer *renderers.MainRenderer) *DocumentRenderer {
	return &DocumentRenderer{mainRenderer}
}

func (r *DocumentRenderer) Render(node *ast.Node) string {
	sb := strings.Builder{}

	for _, child := range node.Children() {
		html := r.mainRenderer.Render(child)

		sb.WriteString(html)

		if len(html) > 0 {
			sb.WriteString("\n")
		}
	}

	return sb.String()
}
