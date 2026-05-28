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

func Test_LinkParser_Parse_Opener(t *testing.T) {
	parser := NewLinkParser(parsers.NewMainDelimiterParser())
	cursor := common.NewCursor("[foo](/url)")
	ctx := inlineparsers.NewContext(nil, common.NewLinkReferenceDefinitionMap())
	node := parser.Parse(cursor, ctx)

	if node == nil {
		assert.NotNil(t, node)
	} else {
		delimiter := ctx.DelimiterStack().Top

		assert.Equal(t, inlinenodes.Text, node.Code)
		assert.Equal(t, "[", node.Text)
		assert.Equal(t, '[', node.Mark)
		assert.Equal(t, cmkdelimiters.LinkOpener, delimiter.Code)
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
		assert.Equal(t, 0, cursor.Index())
	}
}

func Test_LinkParser_Parse_Closer(t *testing.T) {
	linkReferenceDefinitionMap := common.NewLinkReferenceDefinitionMap()
	linkReferenceDefinitionMap.Add(common.NewLink("foo", "/url2", "title2"))
	linkReferenceDefinitionMap.Add(common.NewLink("bar", "/url4", "title4"))
	mainDelimiterParser := parsers.NewMainDelimiterParser()
	nextSiblings1 := []*ast.Node{inlinenodes.NewTextNode("foo")}
	nextSiblings2 := []*ast.Node{cmkinlinenodes.NewLinkNode("/url3", ""), inlinenodes.NewTextNode("bar")}
	node11 := inlinenodes.NewTextNode("[")
	delimiters1 := []*ast.Delimiter{
		ast.NewDelimiter(cmkdelimiters.LinkOpener, '[', 1, true, false, false, false, 0, 0, 0, node11),
	}
	node21 := inlinenodes.NewTextNode("*")
	node22 := inlinenodes.NewTextNode("![")
	delimiters2 := []*ast.Delimiter{
		ast.NewDelimiter(cmkdelimiters.Emphasis, '*', 2, true, false, true, false, 0, '[', 0, node21),
		ast.NewDelimiter(cmkdelimiters.ImageOpener, '!', 1, true, false, false, false, 0, 0, 0, node22),
	}
	delimiters3 := []*ast.Delimiter{
		ast.NewDelimiter(cmkdelimiters.ImageOpener, '[', 1, true, false, false, false, 0, 0, 0, node22),
	}
	parser := NewLinkParser(mainDelimiterParser)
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
		{"[foo](/url 'title')", 4, nextSiblings1, delimiters1, false, cmkinlinenodes.Link, "", "/url", "title", 18},
		{"[foo](/url 'title)", 4, nextSiblings1, delimiters1, false, cmkinlinenodes.Link, "", "/url2", "title2", 4},
		{"[foo][bar]", 4, nextSiblings1, delimiters1, false, cmkinlinenodes.Link, "", "/url4", "title4", 9},
		{"[foo][bar", 4, nextSiblings1, delimiters1, false, cmkinlinenodes.Link, "", "/url2", "title2", 4},
		{"*![foo](/url)", 6, nextSiblings1, delimiters2, true, 0, "", "", "", 6},
		{"*![foo](/url)", 6, nextSiblings1, delimiters3, true, 0, "", "", "", 6},
		{"[[foo](/url3)bar](/url)", 16, nextSiblings2, delimiters1, false, inlinenodes.Text, "]", "", "", 16},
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

func Test_LinkParser_Parse_Nil(t *testing.T) {
	parser := NewLinkParser(parsers.NewMainDelimiterParser())
	node := parser.Parse(common.NewCursor("{foo}"), inlineparsers.NewContext(nil, common.NewLinkReferenceDefinitionMap()))

	assert.Nil(t, node)
}

func Test_parseLink(t *testing.T) {
	nodeMaker := func(destination, title string) *ast.Node {
		return cmkinlinenodes.NewLinkNode(destination, title)
	}
	linkReferenceDefinitionMap := common.NewLinkReferenceDefinitionMap()
	linkReferenceDefinitionMap.Add(common.NewLink("foo bar", "/url2", "title2"))
	mainDelimiterParser := parsers.NewMainDelimiterParser()
	nextSiblings1 := []*ast.Node{inlinenodes.NewTextNode("foo"), inlinenodes.NewTextNode(" "), inlinenodes.NewTextNode("bar")}
	nextSiblings2 := []*ast.Node{inlinenodes.NewTextNode("foo"), inlinenodes.NewTextNode(" "), inlinenodes.NewTextNode("baz")}
	cases := []struct {
		content      string
		advance      int
		linkText     string
		nextSiblings []*ast.Node
		isNil        bool
		destination  string
		title        string
		cursorIndent int
	}{
		// parseLinkWithLeftParenthesis
		{"[foo bar](/url1 'title1')", 8, "foo bar", nextSiblings1, false, "/url1", "title1", 24},
		// parseLinkWithLeftParenthesis
		{"[foo bar](/url1)", 8, "foo bar", nextSiblings1, false, "/url1", "", 15},
		// parseLinkWithLeftParenthesis x -> newLinkNodeByLinkReferenceDefinition
		{"[foo bar](/url1 'title1)", 8, "foo bar", nextSiblings1, false, "/url2", "title2", 8},
		// parseLinkWithLeftParenthesis x -> newLinkNodeByLinkReferenceDefinition x
		{"[foo baz](/url1 'title1)", 8, "foo baz", nextSiblings2, true, "", "", 8},
		// parseLinkWithLeftSquareBracket
		{"[foo baz][foo bar]", 8, "foo baz", nextSiblings2, false, "/url2", "title2", 17},
		// parseLinkWithLeftSquareBracket x -> (!isValidLinkLabel) newLinkNodeByLinkReferenceDefinition
		{"[foo bar][foo baz", 8, "foo bar", nextSiblings1, false, "/url2", "title2", 8},
		// parseLinkWithLeftSquareBracket x -> (!isValidLinkLabel) newLinkNodeByLinkReferenceDefinition x
		{"[foo baz][foo baz", 8, "foo baz", nextSiblings2, true, "", "", 8},
		// parseLinkWithLeftSquareBracket x -> isValidLinkLabel
		{"[foo baz][foo baz]", 8, "foo baz", nextSiblings2, true, "", "", 8},
		// newLinkNodeByLinkReferenceDefinition
		{"[foo bar]{foo bar}", 8, "foo bar", nextSiblings1, false, "/url2", "title2", 8},
		// newLinkNodeByLinkReferenceDefinition x
		{"[foo baz]{foo bar}", 8, "foo baz", nextSiblings2, true, "", "", 8},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		cursor := common.NewCursor(c.content)
		cursor.Advance(c.advance)
		paragraphNode := blocknodes.NewParagraphNode()
		ctx := inlineparsers.NewContext(paragraphNode, linkReferenceDefinitionMap)
		openerNode := inlinenodes.NewTextNode("[")
		opener := ast.NewDelimiter(cmkdelimiters.LinkOpener, '[', 1, true, false, false, false, 0, 0, 0, openerNode)

		ctx.DelimiterStack().Push(opener)

		paragraphNode.AddChild(openerNode)
		for _, next := range c.nextSiblings {
			paragraphNode.AddChild(next)
		}

		node := parseLink(cursor, ctx, opener, c.linkText, mainDelimiterParser, nodeMaker)

		if c.isNil {
			assert.Nil(t, node, message)
		} else if node == nil {
			assert.NotNil(t, node, message)
		} else {
			assert.Equal(t, c.destination, node.Data.(*cmkinlinenodes.LinkData).Destination, message)
			assert.Equal(t, c.title, node.Data.(*cmkinlinenodes.LinkData).Title, message)
			assert.Equal(t, c.cursorIndent, cursor.Index(), message)
		}
	}
}

func Test_parseLinkWithLeftParenthesis(t *testing.T) {
	cases := []struct {
		content      string
		ok           bool
		destination  string
		title        string
		cursorIndent int
	}{
		{`]( /url "title" ) `, true, "/url", "title", 16},
		{`]( /url 'title' ) `, true, "/url", "title", 16},
		{`]( /url (title) ) `, true, "/url", "title", 16},
		{`]( /url ) `, true, "/url", "", 8},
		{`]( </url> ) `, true, "/url", "", 10},
		{`](   ) `, true, "", "", 5},
		{`]( "url" ) `, true, `"url"`, "", 9},
		{`]( /url "title ) `, false, "/url", "", 0},
		{`]( /url 'title ) `, false, "/url", "", 0},
		{`]( /url \(title ) `, false, "/url", "", 0},
		{`]( /ur(l ) `, false, "", "", 0},
		{`]( /ur(()l ) `, false, "", "", 0},
		{`]( /ur(()) `, false, "/ur(())", "", 0},
		{`]( /url "title" ]`, false, "/url", "title", 0},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		cursor := common.NewCursor(c.content)
		ok, destination, title := parseLinkWithLeftParenthesis(cursor)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.destination, destination, message)
		assert.Equal(t, c.title, title, message)
		assert.Equal(t, c.cursorIndent, cursor.Index(), message)
	}
}

func Test_parseLinkWithLeftSquareBracket(t *testing.T) {
	cases := []struct {
		content          string
		linkLabel        string
		ok               bool
		isValidLinkLabel bool
		destination      string
		title            string
		cursorIndent     int
	}{
		{`][foo] `, "text", true, true, "/url", "title", 5},
		{`][] `, "foo", true, true, "/url", "title", 2},
		{`][foo `, "text", false, false, "", "", 0},
		{`][ `, "foo", false, false, "", "", 0},
		{`][] `, "bar", false, true, "", "", 0},
		{`][bar] `, "foo", false, true, "", "", 0},
	}
	ctx := inlineparsers.NewContext(nil, common.NewLinkReferenceDefinitionMap())

	ctx.LinkReferenceDefinitionMap().Add(common.NewLink("foo", "/url", "title"))

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		cursor := common.NewCursor(c.content)
		ok, validLinkLabel, destination, title := parseLinkWithLeftSquareBracket(cursor, ctx, c.linkLabel)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.isValidLinkLabel, validLinkLabel, message)
		assert.Equal(t, c.destination, destination, message)
		assert.Equal(t, c.title, title, message)
		assert.Equal(t, c.cursorIndent, cursor.Index(), message)
	}
}
