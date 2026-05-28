package renderers

import "github.com/LeoOnTheEarth/go-markd/ast"

type RenderableNode struct {
	node     *ast.Node
	renderer NodeRenderer
	dumper   ast.NodeDumper
}

func NewRenderableNode(node *ast.Node, renderer NodeRenderer, dumper ast.NodeDumper) *RenderableNode {
	return &RenderableNode{node, renderer, dumper}
}

func (r *RenderableNode) Node() *ast.Node {
	return r.node
}

func (r *RenderableNode) String() string {
	return r.renderer.Render(r.node)
}

func (r *RenderableNode) Dump() string {
	return r.dumper(r.node)
}
