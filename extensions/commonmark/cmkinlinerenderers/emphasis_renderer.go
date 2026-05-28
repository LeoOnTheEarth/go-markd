package cmkinlinerenderers

import (
	"fmt"
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/renderers"
)

type EmphasisRenderer struct {
	mainRenderer *renderers.MainRenderer
}

func NewEmphasisRenderer(mainRenderer *renderers.MainRenderer) *EmphasisRenderer {
	return &EmphasisRenderer{mainRenderer: mainRenderer}
}

func (r *EmphasisRenderer) Render(node *ast.Node) string {
	sb := strings.Builder{}

	for _, child := range node.Children() {
		sb.WriteString(r.mainRenderer.Render(child))
	}

	return fmt.Sprintf("<em>%s</em>", sb.String())
}
