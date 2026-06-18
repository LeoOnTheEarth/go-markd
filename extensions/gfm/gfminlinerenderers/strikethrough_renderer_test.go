package gfminlinerenderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/gfm/gfminlinenodes"
	"github.com/LeoOnTheEarth/go-markd/renderers"
	"github.com/LeoOnTheEarth/go-markd/renderers/inlinerenderers"

	"github.com/stretchr/testify/assert"
)

func Test_StrikethroughRenderer_Render(t *testing.T) {
	mainRenderer := renderers.NewMainRenderer()
	mainRenderer.Add(inlinenodes.Text, inlinerenderers.NewTextRenderer())

	node1 := gfminlinenodes.NewStrikethroughNode()
	node2 := inlinenodes.NewTextNode("Hello")
	node3 := inlinenodes.NewTextNode(" ")
	node4 := inlinenodes.NewTextNode("World")

	node1.AddChild(node2)
	node1.AddChild(node3)
	node1.AddChild(node4)

	assert.Equal(t, "<del>Hello World</del>", NewStrikethroughRenderer(mainRenderer).Render(node1))
}
