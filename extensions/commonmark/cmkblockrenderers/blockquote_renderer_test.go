package cmkblockrenderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/renderers"
	"github.com/LeoOnTheEarth/go-markd/renderers/blockrenderers"
	"github.com/LeoOnTheEarth/go-markd/renderers/inlinerenderers"

	"github.com/stretchr/testify/assert"
)

func Test_BlockQuoteRenderer_Render(t *testing.T) {
	mainRenderer := renderers.NewMainRenderer()
	mainRenderer.Add(blocknodes.Paragraph, blockrenderers.NewParagraphRenderer(mainRenderer, nil))
	mainRenderer.Add(inlinenodes.Text, inlinerenderers.NewTextRenderer())

	node := cmkblocknodes.NewBlockquoteNode()
	paragraph := blocknodes.NewParagraphNode()
	child1 := inlinenodes.NewTextNode("Hello")
	child2 := inlinenodes.NewTextNode(" ")
	child3 := inlinenodes.NewTextNode("World")

	node.AddChild(paragraph)
	paragraph.AddChild(child1)
	paragraph.AddChild(child2)
	paragraph.AddChild(child3)

	assert.Equal(t, "<blockquote>\n<p>Hello World</p>\n</blockquote>", NewBlockQuoteRenderer(mainRenderer).Render(node))
}
