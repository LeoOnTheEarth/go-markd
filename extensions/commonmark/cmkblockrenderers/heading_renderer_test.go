package cmkblockrenderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/renderers"
	"github.com/LeoOnTheEarth/go-markd/renderers/inlinerenderers"

	"github.com/stretchr/testify/assert"
)

func Test_HeadingRenderer_Render(t *testing.T) {
	mainRenderer := renderers.NewMainRenderer()
	mainRenderer.Add(inlinenodes.Text, inlinerenderers.NewTextRenderer())

	node := cmkblocknodes.NewHeadingNode('#', 2)
	child1 := inlinenodes.NewTextNode("Hello")
	child2 := inlinenodes.NewTextNode(" ")
	child3 := inlinenodes.NewTextNode("World")

	node.AddChild(child1)
	node.AddChild(child2)
	node.AddChild(child3)

	assert.Equal(t, "<h2>Hello World</h2>", NewHeadingRenderer(mainRenderer).Render(node))
}
