package cmkinlinerenderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"

	"github.com/stretchr/testify/assert"
)

func Test_ImageRenderer_Render(t *testing.T) {
	node := cmkinlinenodes.NewImageNode("/url", "title")
	renderer := NewImageRenderer()

	assert.Equal(t, `<img src="/url" alt="" title="title" />`, renderer.Render(node))
}

func Test_ImageRenderer_Render_WithoutTitle(t *testing.T) {
	node := cmkinlinenodes.NewImageNode("/url", "")
	renderer := NewImageRenderer()

	assert.Equal(t, `<img src="/url" alt="" />`, renderer.Render(node))
}

func Test_ImageRenderer_Render_WithChildNodes(t *testing.T) {
	node := cmkinlinenodes.NewImageNode("/url", "title")
	child1 := inlinenodes.NewTextNode("Hello")
	child2 := inlinenodes.NewTextNode(" ")
	child3 := inlinenodes.NewTextNode("World")
	renderer := NewImageRenderer()

	node.AddChild(child1)
	node.AddChild(child2)
	node.AddChild(child3)

	assert.Equal(t, `<img src="/url" alt="Hello World" title="title" />`, renderer.Render(node))
}
