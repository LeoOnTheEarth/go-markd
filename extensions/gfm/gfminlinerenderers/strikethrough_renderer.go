package gfminlinerenderers

import (
	"fmt"
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/renderers"
)

type StrikethroughRenderer struct {
	mainRenderer *renderers.MainRenderer
}

func NewStrikethroughRenderer(mainRenderer *renderers.MainRenderer) *StrikethroughRenderer {
	return &StrikethroughRenderer{mainRenderer: mainRenderer}
}

func (r *StrikethroughRenderer) Render(node *ast.Node) string {
	sb := strings.Builder{}

	for _, child := range node.Children() {
		sb.WriteString(r.mainRenderer.Render(child))
	}

	return fmt.Sprintf("<del>%s</del>", sb.String())
}
