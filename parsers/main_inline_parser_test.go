package parsers

import (
	"strings"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"

	"github.com/stretchr/testify/assert"
)

func Test_MainInlineParser_Parse(t *testing.T) {
	// parse empty content
	paragraph := blocknodes.NewParagraphNode()
	mainInlineParser := newTestMainInlineParser()
	mainInlineParser.Parse("", paragraph)

	assert.Nil(t, paragraph.FirstChild)

	// parse normal content
	paragraph = blocknodes.NewParagraphNode()
	mainInlineParser = newTestMainInlineParser()
	inlineParser1 := &testInlineParser1{node: inlinenodes.NewTextNode("bar"), newCursorIndex: 8}
	mainInlineParser.inlineParserProvider.Add("`", inlineParser1, 0)

	mainInlineParser.Parse("foo `bar` foobar", paragraph)

	assert.Equal(t, 3, paragraph.ChildCount())
	assert.Equal(t, inlinenodes.Text, paragraph.FirstChild.Code)
	assert.Equal(t, "foo ", paragraph.FirstChild.Text)
	assert.Equal(t, inlinenodes.Text, paragraph.FirstChild.Next.Code)
	assert.Equal(t, "bar", paragraph.FirstChild.Next.Text)
	assert.Equal(t, inlinenodes.Text, paragraph.LastChild.Code)
	assert.Equal(t, " foobar", paragraph.LastChild.Text)
}

func Test_MainInlineParser_parseInlineNode(t *testing.T) {
	// parser not found, and new node is nil
	mainInlineParser := newTestMainInlineParser()
	paragraph := blocknodes.NewParagraphNode()
	ctx := inlineparsers.NewContext(paragraph, common.NewLinkReferenceDefinitionMap())
	cursor := common.NewCursor("foobar")
	newNode := mainInlineParser.parseInlineNode(cursor, ctx)

	assert.Nil(t, newNode)
	assert.Equal(t, "f", ctx.PlainText().String())
	assert.Equal(t, 0, cursor.Index())

	// parser found, but new node is nil
	mainInlineParser = newTestMainInlineParser()
	paragraph = blocknodes.NewParagraphNode()
	ctx = inlineparsers.NewContext(paragraph, common.NewLinkReferenceDefinitionMap())
	inlineParser1 := &testInlineParser1{node: nil, newCursorIndex: 4}
	cursor = common.NewCursor("foo:`bar`")
	cursor.Advance(4)
	ctx.PlainText().WriteString("foo:")
	mainInlineParser.inlineParserProvider.Add("`", inlineParser1, 0)
	newNode = mainInlineParser.parseInlineNode(cursor, ctx)

	assert.Nil(t, newNode)
	assert.Equal(t, inlinenodes.Text, paragraph.FirstChild.Code)
	assert.Equal(t, "foo:", paragraph.FirstChild.Text)
	assert.Equal(t, "`", ctx.PlainText().String())
	assert.Equal(t, 4, cursor.Index())

	// parser found, and new node is not nil
	mainInlineParser = newTestMainInlineParser()
	paragraph = blocknodes.NewParagraphNode()
	ctx = inlineparsers.NewContext(paragraph, common.NewLinkReferenceDefinitionMap())
	inlineParser1 = &testInlineParser1{node: inlinenodes.NewTextNode("bar"), newCursorIndex: 8}
	cursor = common.NewCursor("foo:`bar`")
	cursor.Advance(4)
	ctx.PlainText().WriteString("foo:")
	mainInlineParser.inlineParserProvider.Add("`", inlineParser1, 0)
	newNode = mainInlineParser.parseInlineNode(cursor, ctx)

	if newNode == nil {
		assert.NotNil(t, newNode)
	} else {
		assert.Equal(t, inlinenodes.Text, paragraph.FirstChild.Code)
		assert.Equal(t, "foo:", paragraph.FirstChild.Text)
		assert.Equal(t, inlinenodes.Text, newNode.Code)
		assert.Equal(t, "bar", newNode.Text)
		assert.Equal(t, 0, ctx.PlainText().Len())
		assert.Equal(t, 8, cursor.Index())
	}
}

func Test_MainInlineParser_addLastTextNode(t *testing.T) {
	mainInlineParser := newTestMainInlineParser()

	paragraph1 := blocknodes.NewParagraphNode()
	sb1 := &strings.Builder{}
	sb1.WriteString("foobar")
	mainInlineParser.addLastTextNode(sb1, paragraph1)

	assert.Equal(t, inlinenodes.Text, paragraph1.FirstChild.Code)
	assert.Equal(t, "foobar", paragraph1.FirstChild.Text)
	assert.Equal(t, 0, sb1.Len())

	paragraph2 := blocknodes.NewParagraphNode()
	sb2 := &strings.Builder{}
	sb2.WriteString("")
	mainInlineParser.addLastTextNode(sb2, paragraph2)

	assert.Nil(t, paragraph2.FirstChild)
	assert.Equal(t, 0, sb2.Len())
}

func newTestMainInlineParser() *MainInlineParser {
	return NewMainInlineParser(
		NewMainDelimiterParser(),
		inlineparsers.NewInlineParserProvider(),
		common.NewLinkReferenceDefinitionMap(),
	)
}

type testInlineParser1 struct {
	node           *ast.Node
	newCursorIndex int
}

func (p *testInlineParser1) Parse(cursor *common.Cursor, ctx *inlineparsers.Context) *ast.Node {
	cursor.AdvanceTo(p.newCursorIndex)

	return p.node
}
