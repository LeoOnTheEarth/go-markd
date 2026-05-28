package cmkblockrenderers

import (
	"fmt"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblockparsers"
	"github.com/LeoOnTheEarth/go-markd/renderers"
	"github.com/LeoOnTheEarth/go-markd/renderers/blockrenderers"
	"github.com/LeoOnTheEarth/go-markd/renderers/inlinerenderers"

	"github.com/stretchr/testify/assert"
)

func Test_ListRenderer_Render_ForBulletListType(t *testing.T) {
	for _, isTight := range []bool{true, false} {
		renderer := newTestListRenderer()
		node := cmkblocknodes.NewListNode(cmkblocknodes.BulletListType, '-', 0, rune(0))
		item1 := cmkblocknodes.NewListItemNode(cmkblocknodes.BulletListType, '-')
		item2 := cmkblocknodes.NewListItemNode(cmkblocknodes.BulletListType, '-')
		paragraph1 := blocknodes.NewParagraphNode()
		paragraph1Text := inlinenodes.NewTextNode("foo")
		paragraph2 := blocknodes.NewParagraphNode()
		paragraph2Text := inlinenodes.NewTextNode("bar")

		node.Data.(*cmkblocknodes.ListData).IsTight = isTight
		item1.Data.(*cmkblocknodes.ListItemData).IsTight = !isTight
		item2.Data.(*cmkblocknodes.ListItemData).IsTight = isTight

		node.AddChild(item1)
		node.AddChild(item2)
		item1.AddChild(paragraph1)
		paragraph1.AddChild(paragraph1Text)
		item2.AddChild(paragraph2)
		paragraph2.AddChild(paragraph2Text)

		html := "<ul>\n<li>foo</li>\n<li>bar</li>\n</ul>"
		if !isTight {
			html = "<ul>\n<li>\n<p>foo</p>\n</li>\n<li>\n<p>bar</p>\n</li>\n</ul>"
		}

		assert.Equal(t, html, renderer.Render(node))
	}
}

func Test_ListRenderer_Render_ForOrderedListType(t *testing.T) {
	for _, startNumber := range []int{1, 5} {
		for _, isTight := range []bool{true, false} {
			renderer := newTestListRenderer()
			node := cmkblocknodes.NewListNode(cmkblocknodes.OrderedListType, rune('0'+startNumber), startNumber, '.')
			item1 := cmkblocknodes.NewListItemNode(cmkblocknodes.OrderedListType, rune('0'+startNumber))
			item2 := cmkblocknodes.NewListItemNode(cmkblocknodes.OrderedListType, rune('0'+startNumber+1))
			paragraph1 := blocknodes.NewParagraphNode()
			paragraph1Text := inlinenodes.NewTextNode("foo")
			paragraph2 := blocknodes.NewParagraphNode()
			paragraph2Text := inlinenodes.NewTextNode("bar")

			node.Data.(*cmkblocknodes.ListData).IsTight = isTight
			item1.Data.(*cmkblocknodes.ListItemData).IsTight = !isTight
			item2.Data.(*cmkblocknodes.ListItemData).IsTight = isTight

			node.AddChild(item1)
			node.AddChild(item2)
			item1.AddChild(paragraph1)
			paragraph1.AddChild(paragraph1Text)
			item2.AddChild(paragraph2)
			paragraph2.AddChild(paragraph2Text)

			startAttribute := ""
			if startNumber > 1 {
				startAttribute = fmt.Sprintf(` start="%d"`, startNumber)
			}
			html := fmt.Sprintf("<ol%s>\n<li>foo</li>\n<li>bar</li>\n</ol>", startAttribute)
			if !isTight {
				html = fmt.Sprintf("<ol%s>\n<li>\n<p>foo</p>\n</li>\n<li>\n<p>bar</p>\n</li>\n</ol>", startAttribute)
			}

			assert.Equal(t, html, renderer.Render(node))
		}
	}
}

func Test_ListRenderer_Render_ForNotTight1(t *testing.T) {
	renderer := newTestListRenderer()
	node := cmkblocknodes.NewListNode(cmkblocknodes.BulletListType, '-', 0, rune(0))
	item1 := cmkblocknodes.NewListItemNode(cmkblocknodes.BulletListType, '-')
	item2 := cmkblocknodes.NewListItemNode(cmkblocknodes.BulletListType, '-')
	paragraph1 := blocknodes.NewParagraphNode()
	paragraph2 := blocknodes.NewParagraphNode()
	paragraph1Text := inlinenodes.NewTextNode("foo")
	paragraph2Text := inlinenodes.NewTextNode("bar")
	paragraph3 := blocknodes.NewParagraphNode()
	paragraph3Text := inlinenodes.NewTextNode("foobar")

	node.Data.(*cmkblocknodes.ListData).IsTight = false
	item1.Data.(*cmkblocknodes.ListItemData).IsTight = false

	node.AddChild(item1)
	node.AddChild(item2)
	item1.AddChild(paragraph1)
	item1.AddChild(paragraph2)
	paragraph1.AddChild(paragraph1Text)
	paragraph2.AddChild(paragraph2Text)
	item2.AddChild(paragraph3)
	paragraph3.AddChild(paragraph3Text)

	html := "<ul>\n<li>\n<p>foo</p>\n<p>bar</p>\n</li>\n<li>\n<p>foobar</p>\n</li>\n</ul>"

	assert.Equal(t, html, renderer.Render(node))
}

func Test_ListRenderer_Render_ForNotTight2(t *testing.T) {
	renderer := newTestListRenderer()
	node := cmkblocknodes.NewListNode(cmkblocknodes.BulletListType, '-', 0, rune(0))
	item1 := cmkblocknodes.NewListItemNode(cmkblocknodes.BulletListType, '-')
	item2 := cmkblocknodes.NewListItemNode(cmkblocknodes.BulletListType, '-')
	heading1 := cmkblocknodes.NewHeadingNode('#', 2)
	heading1Text := inlinenodes.NewTextNode("foo")
	paragraph1 := blocknodes.NewParagraphNode()
	paragraph1Text := inlinenodes.NewTextNode("bar")
	fencedCode1 := cmkblocknodes.NewFencedCodeNode('`', "")
	paragraph2 := blocknodes.NewParagraphNode()
	paragraph2Text := inlinenodes.NewTextNode("foobar")

	node.Data.(*cmkblocknodes.ListData).IsTight = false
	item1.Data.(*cmkblocknodes.ListItemData).IsTight = false
	fencedCode1.Text = `test := true`

	node.AddChild(item1)
	node.AddChild(item2)
	item1.AddChild(heading1)
	item1.AddChild(paragraph1)
	item1.AddChild(fencedCode1)
	heading1.AddChild(heading1Text)
	paragraph1.AddChild(paragraph1Text)
	item2.AddChild(paragraph2)
	paragraph2.AddChild(paragraph2Text)

	html := "<ul>\n<li>\n<h2>foo</h2>\n<p>bar</p>\n<pre><code>test := true</code></pre>\n</li>\n<li>\n<p>foobar</p>\n</li>\n</ul>"

	assert.Equal(t, html, renderer.Render(node))
}

func newTestListRenderer() *ListRenderer {
	mainRenderer := renderers.NewMainRenderer()
	mainRenderer.Add(blocknodes.Paragraph, blockrenderers.NewParagraphRenderer(mainRenderer, &cmkblockparsers.CommonMarkRenderParagraphTagDecisionMaker{}))
	mainRenderer.Add(cmkblocknodes.Heading, NewHeadingRenderer(mainRenderer))
	mainRenderer.Add(cmkblocknodes.FencedCode, NewFencedCodeRenderer())
	mainRenderer.Add(inlinenodes.Text, inlinerenderers.NewTextRenderer())

	return NewListRenderer(mainRenderer)
}
