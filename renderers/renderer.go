package renderers

import "github.com/LeoOnTheEarth/go-markd/ast"

type NodeRenderer interface {
	Render(node *ast.Node) string
}

type MainRenderer struct {
	renderers map[ast.NodeCode]NodeRenderer
}

func NewMainRenderer() *MainRenderer {
	return &MainRenderer{
		renderers: map[ast.NodeCode]NodeRenderer{},
	}
}

func (r *MainRenderer) Add(nodeCode ast.NodeCode, renderer NodeRenderer) {
	r.renderers[nodeCode] = renderer
}

// Render returns a rendered string
func (r *MainRenderer) Render(node *ast.Node) string {
	if renderer, exist := r.renderers[node.Code]; exist == true {
		return renderer.Render(node)
	}

	return ""
}
