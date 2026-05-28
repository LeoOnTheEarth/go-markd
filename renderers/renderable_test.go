package renderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"

	"github.com/stretchr/testify/assert"
)

func Test_NewRenderableNode(t *testing.T) {
	mainRenderer := NewMainRenderer()
	nameProvider := ast.NewNodeNameProvider()
	dumper := ast.NewDumper(nameProvider)
	node := blocknodes.NewParagraphNode()
	dumped := `<1102 block mark="NULL" line="0:0">
`

	n1 := NewRenderableNode(node, mainRenderer, dumper.DumpNode)
	assert.Equal(t, node, n1.Node())
	assert.Equal(t, "", n1.String())
	assert.Equal(t, dumped, n1.Dump())

	mainRenderer.Add(blocknodes.Paragraph, &testRenderer{})

	n2 := NewRenderableNode(node, mainRenderer, dumper.DumpNode)

	assert.Equal(t, node, n2.Node())
	assert.Equal(t, "<p>Hello World</p>", n2.String())
	assert.Equal(t, dumped, n2.Dump())
}

type testRenderer struct{}

func (r *testRenderer) Render(node *ast.Node) string {
	return "<p>Hello World</p>"
}
