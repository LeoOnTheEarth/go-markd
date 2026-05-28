package cmkinlinerenderers

import (
	"fmt"
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/renderers"
)

type StrongRenderer struct {
	mainRenderer *renderers.MainRenderer
}

func NewStrongRenderer(mainRenderer *renderers.MainRenderer) *StrongRenderer {
	return &StrongRenderer{mainRenderer: mainRenderer}
}

func (r *StrongRenderer) Render(node *ast.Node) string {
	sb := strings.Builder{}

	for _, child := range node.Children() {
		sb.WriteString(r.mainRenderer.Render(child))
	}

	return fmt.Sprintf("<strong>%s</strong>", sb.String())
}
