package cmkinlinerenderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/renderers"
	"github.com/LeoOnTheEarth/go-markd/renderers/inlinerenderers"

	"github.com/stretchr/testify/assert"
)

func Test_LinkRenderer_Render(t *testing.T) {
	mainRenderer := renderers.NewMainRenderer()
	mainRenderer.Add(inlinenodes.Text, inlinerenderers.NewTextRenderer())

	node := cmkinlinenodes.NewLinkNode("/url", "title")

	assert.Equal(t, `<a href="/url" title="title"></a>`, NewLinkRenderer(mainRenderer).Render(node))
}

func Test_LinkRenderer_Render_WithoutTitle(t *testing.T) {
	mainRenderer := renderers.NewMainRenderer()
	mainRenderer.Add(inlinenodes.Text, inlinerenderers.NewTextRenderer())

	node := cmkinlinenodes.NewLinkNode("/url", "")

	assert.Equal(t, `<a href="/url"></a>`, NewLinkRenderer(mainRenderer).Render(node))
}

func Test_LinkRenderer_Render_WithChildNodes(t *testing.T) {
	mainRenderer := renderers.NewMainRenderer()
	mainRenderer.Add(inlinenodes.Text, inlinerenderers.NewTextRenderer())

	node := cmkinlinenodes.NewLinkNode("/url", "title")
	child1 := inlinenodes.NewTextNode("Hello")
	child2 := inlinenodes.NewTextNode(" ")
	child3 := inlinenodes.NewTextNode("World")

	node.AddChild(child1)
	node.AddChild(child2)
	node.AddChild(child3)

	assert.Equal(t, `<a href="/url" title="title">Hello World</a>`, NewLinkRenderer(mainRenderer).Render(node))
}
