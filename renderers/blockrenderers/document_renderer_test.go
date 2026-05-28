package blockrenderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/renderers"

	"github.com/stretchr/testify/assert"
)

func Test_DocumentRenderer_Render(t *testing.T) {
	mainRenderer := renderers.NewMainRenderer()
	mainRenderer.Add(blocknodes.Paragraph, &testRenderer1{})
	documentRenderer := NewDocumentRenderer(mainRenderer)
	node1 := blocknodes.NewDocumentNode()
	node2 := blocknodes.NewParagraphNode()

	node1.AddChild(node2)

	html := documentRenderer.Render(node1)

	assert.Equal(t, html, "<p>Hello World</p>\n")
}

type testRenderer1 struct{}

func (r *testRenderer1) Render(node *ast.Node) string {
	return "<p>Hello World</p>"
}
