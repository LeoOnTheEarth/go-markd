package renderers

import (
	"strings"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_Renderer(t *testing.T) {
	renderer := NewMainRenderer()

	assert.NotNil(t, renderer.renderers)
	assert.Zero(t, len(renderer.renderers))

	var (
		codeNode0 ast.NodeCode = 0
		codeNode1 ast.NodeCode = 1
		codeNode2 ast.NodeCode = 2
		codeNode3 ast.NodeCode = 3
	)
	n0 := ast.NewBlockNode(' ', codeNode0)
	n1 := ast.NewBlockNode('>', codeNode1)
	n2 := ast.NewBlockNode('*', codeNode2)
	n3 := ast.NewBlockNode('`', codeNode3)

	n0.AddChild(n1)
	n0.AddChild(n2)
	n0.AddChild(n3)

	renderer.Add(codeNode0, &testNodeRenderer0{mainRenderer: renderer})
	renderer.Add(codeNode1, &testNodeRenderer1{})
	renderer.Add(codeNode2, &testNodeRenderer2{})

	assert.Equal(t, 3, len(renderer.renderers))

	assert.Equal(t, "<node1>test1 contents</node1>", renderer.Render(n1))
	assert.Equal(t, "<node2>test2 contents</node2>", renderer.Render(n2))
	assert.Equal(t, "", renderer.Render(n3))
	assert.Equal(
		t,
		"<node0>\n  <node1>test1 contents</node1>\n  <node2>test2 contents</node2>\n  \n</node0>",
		renderer.Render(n0),
	)
}

type testNodeRenderer0 struct {
	mainRenderer *MainRenderer
}
type testNodeRenderer1 struct{}
type testNodeRenderer2 struct{}

func (r *testNodeRenderer0) Render(node *ast.Node) string {
	sb := strings.Builder{}

	sb.WriteString("<node0>\n")

	for _, child := range node.Children() {
		sb.WriteString("  ")
		sb.WriteString(r.mainRenderer.Render(child))
		sb.WriteString("\n")
	}

	sb.WriteString("</node0>")

	return sb.String()
}

func (r *testNodeRenderer1) Render(node *ast.Node) string {
	return "<node1>test1 contents</node1>"
}

func (r *testNodeRenderer2) Render(node *ast.Node) string {
	return "<node2>test2 contents</node2>"
}
