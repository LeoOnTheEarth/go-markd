package blockrenderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/renderers"

	"github.com/stretchr/testify/assert"
)

func Test_ParagraphRenderer_Render(t *testing.T) {
	mainRenderer := renderers.NewMainRenderer()
	mainRenderer.Add(inlinenodes.Text, &testRenderer2{})
	paragraphRenderer := NewParagraphRenderer(mainRenderer, nil)
	node1 := blocknodes.NewParagraphNode()
	node2 := inlinenodes.NewTextNode("Hello")
	node3 := inlinenodes.NewTextNode(" ")
	node4 := inlinenodes.NewTextNode("World")

	node1.AddChild(node2)
	node1.AddChild(node3)
	node1.AddChild(node4)

	html := paragraphRenderer.Render(node1)

	assert.Equal(t, html, "<p>Hello World</p>")
}

func Test_ParagraphRenderer_RenderWithRenderParagraphTagDecisionMaker(t *testing.T) {
	mainRenderer := renderers.NewMainRenderer()
	mainRenderer.Add(inlinenodes.Text, &testRenderer2{})
	paragraphRenderer := NewParagraphRenderer(mainRenderer, &testRenderParagraphTagDecisionMaker{})
	node1 := blocknodes.NewParagraphNode()
	node2 := inlinenodes.NewTextNode("Hello")
	node3 := inlinenodes.NewTextNode(" ")
	node4 := inlinenodes.NewTextNode("World")

	node1.AddChild(node2)
	node1.AddChild(node3)
	node1.AddChild(node4)

	html := paragraphRenderer.Render(node1)

	assert.Equal(t, html, "Hello World")
}

type testRenderer2 struct{}

func (r *testRenderer2) Render(node *ast.Node) string {
	return node.Text
}

type testRenderParagraphTagDecisionMaker struct{}

func (m *testRenderParagraphTagDecisionMaker) ShouldRender(n *ast.Node) bool {
	return false
}
