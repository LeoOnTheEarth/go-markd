package cmkinlinerenderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/renderers"
	"github.com/LeoOnTheEarth/go-markd/renderers/inlinerenderers"

	"github.com/stretchr/testify/assert"
)

func Test_EmphasisRenderer_Render(t *testing.T) {
	mainRenderer := renderers.NewMainRenderer()
	mainRenderer.Add(inlinenodes.Text, inlinerenderers.NewTextRenderer())

	node1 := cmkinlinenodes.NewStrongNode('*')
	node2 := inlinenodes.NewTextNode("Hello")
	node3 := inlinenodes.NewTextNode(" ")
	node4 := inlinenodes.NewTextNode("World")

	node1.AddChild(node2)
	node1.AddChild(node3)
	node1.AddChild(node4)

	assert.Equal(t, "<em>Hello World</em>", NewEmphasisRenderer(mainRenderer).Render(node1))
}
