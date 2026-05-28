package cmkinlineparsers

import (
	"fmt"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkdelimiters"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/parsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"

	"github.com/stretchr/testify/assert"
)

func Test_ImageParser_Parse_Opener(t *testing.T) {
	parser := NewImageParser(parsers.NewMainDelimiterParser())
	cursor := common.NewCursor("![foo](/url)")
	ctx := inlineparsers.NewContext(nil, common.NewLinkReferenceDefinitionMap())
	node := parser.Parse(cursor, ctx)

	if node == nil {
		assert.NotNil(t, node)
	} else {
		delimiter := ctx.DelimiterStack().Top

		assert.Equal(t, inlinenodes.Text, node.Code)
		assert.Equal(t, "![", node.Text)
		assert.Equal(t, '!', node.Mark)
		assert.Equal(t, cmkdelimiters.ImageOpener, delimiter.Code)
		assert.Equal(t, '[', delimiter.Mark)
		assert.Equal(t, 1, delimiter.Length)
		assert.Equal(t, 1, delimiter.OriginalLength)
		assert.True(t, delimiter.CanOpen)
		assert.False(t, delimiter.CanClose)
		assert.False(t, delimiter.IsLeftFlanking)
		assert.False(t, delimiter.IsRightFlanking)
		assert.Equal(t, rune(0), delimiter.PreviousChar)
		assert.Equal(t, rune(0), delimiter.NextChar)
		assert.Equal(t, 0, delimiter.CharIndex)
		assert.Equal(t, node, delimiter.InlineNode)
		assert.Equal(t, 1, cursor.Index())
	}
}

func Test_ImageParser_Parse_Closer(t *testing.T) {
	linkReferenceDefinitionMap := common.NewLinkReferenceDefinitionMap()
	linkReferenceDefinitionMap.Add(common.NewLink("foo", "/url1", "title1"))
	linkReferenceDefinitionMap.Add(common.NewLink("bar", "/url2", "title2"))
	mainDelimiterParser := parsers.NewMainDelimiterParser()
	nextSiblings := []*ast.Node{inlinenodes.NewTextNode("foo")}
	node1 := inlinenodes.NewTextNode("![")
	delimiters1 := []*ast.Delimiter{
		ast.NewDelimiter(cmkdelimiters.ImageOpener, '[', 1, true, false, false, false, 0, 0, 0, node1),
	}
	node21 := inlinenodes.NewTextNode("*")
	node22 := inlinenodes.NewTextNode("[")
	delimiters2 := []*ast.Delimiter{
		ast.NewDelimiter(cmkdelimiters.Emphasis, '*', 1, true, false, false, false, 0, 0, 0, node21),
	}
	delimiters3 := []*ast.Delimiter{
		ast.NewDelimiter(cmkdelimiters.LinkOpener, '[', 1, true, false, false, false, 0, 0, 0, node22),
	}
	parser := NewImageParser(mainDelimiterParser)
	cases := []struct {
		content      string
		advance      int
		nextSiblings []*ast.Node
		delimiters   []*ast.Delimiter
		isNil        bool
		code         ast.NodeCode
		text         string
		destination  string
		title        string
		cursorIndent int
	}{
		{"![foo](/url 'title')", 5, nextSiblings, delimiters1, false, cmkinlinenodes.Image, "", "/url", "title", 19},
		{"![foo](/url 'title)", 5, nextSiblings, delimiters1, false, cmkinlinenodes.Image, "", "/url1", "title1", 5},
		{"![foo][bar]", 5, nextSiblings, delimiters1, false, cmkinlinenodes.Image, "", "/url2", "title2", 10},
		{"![foo][bar", 5, nextSiblings, delimiters1, false, cmkinlinenodes.Image, "", "/url1", "title1", 5},
		{"*[foo](/url)", 5, nextSiblings, delimiters2, true, 0, "", "", "", 5},
		{"[foo](/url)", 4, nextSiblings, delimiters3, true, 0, "", "", "", 4},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		cursor := common.NewCursor(c.content)
		cursor.Advance(c.advance)
		paragraphNode := blocknodes.NewParagraphNode()
		ctx := inlineparsers.NewContext(paragraphNode, linkReferenceDefinitionMap)

		for _, delimiter := range c.delimiters {
			ctx.DelimiterStack().Push(delimiter)
			paragraphNode.AddChild(delimiter.InlineNode)
		}

		for _, next := range c.nextSiblings {
			paragraphNode.AddChild(next)
		}

		node := parser.Parse(cursor, ctx)

		if c.isNil {
			assert.Nil(t, node, message)
		} else if node == nil {
			assert.NotNil(t, node, message)
		} else {
			assert.Equal(t, c.code, node.Code, message)
			assert.Equal(t, c.text, node.Text, message)
			assert.Equal(t, c.cursorIndent, cursor.Index(), message)

			if c.code == cmkinlinenodes.Link {
				assert.Equal(t, c.destination, node.Data.(*cmkinlinenodes.LinkData).Destination, message)
				assert.Equal(t, c.title, node.Data.(*cmkinlinenodes.LinkData).Title, message)
			}
		}
	}
}

func Test_ImageParser_Parse_Nil(t *testing.T) {
	parser := NewImageParser(parsers.NewMainDelimiterParser())
	node1 := parser.Parse(common.NewCursor("!{foo}"), inlineparsers.NewContext(nil, common.NewLinkReferenceDefinitionMap()))

	assert.Nil(t, node1)

	node2 := parser.Parse(common.NewCursor("{foo}"), inlineparsers.NewContext(nil, common.NewLinkReferenceDefinitionMap()))

	assert.Nil(t, node2)
}
