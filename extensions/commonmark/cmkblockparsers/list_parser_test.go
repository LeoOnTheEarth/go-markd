package cmkblockparsers

import (
	"fmt"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/blockparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"

	"github.com/stretchr/testify/assert"
)

func Test_ListStartParser_Start(t *testing.T) {
	var listItemContinueParser *ListItemContinueParser
	parser := NewListStartParser()
	listContinuableParser1 := NewListContinueParser(cmkblocknodes.BulletListType, '-', 0, rune(0))
	listContinuableParser1.Node().AddChild(newTestBulletListItemNode('-'))
	listContinuableParser2 := NewListContinueParser(cmkblocknodes.BulletListType, '-', 0, rune(0))
	listContinuableParser3 := NewListContinueParser(cmkblocknodes.OrderedListType, '1', 1, '.')
	cases := []struct {
		text                     string
		currentContinuableParser blockparsers.ContinueParser
		listContinueParser       *ListContinueParser
		listItemContinueParser   *ListItemContinueParser
	}{
		{
			"- foo",
			nil,
			NewListContinueParser(cmkblocknodes.BulletListType, '-', 0, rune(0)),
			NewListItemContinueParser(cmkblocknodes.BulletListType, '-', 2),
		},
		{
			"- bar",
			listContinuableParser1,
			nil,
			NewListItemContinueParser(cmkblocknodes.BulletListType, '-', 2),
		},
		{
			"- bar",
			listContinuableParser2,
			nil,
			NewListItemContinueParser(cmkblocknodes.BulletListType, '-', 2),
		},
		{
			"  - foo",
			nil,
			NewListContinueParser(cmkblocknodes.BulletListType, '-', 0, rune(0)),
			NewListItemContinueParser(cmkblocknodes.BulletListType, '-', 4),
		},
		{
			"-   \tfoo",
			nil,
			NewListContinueParser(cmkblocknodes.BulletListType, '-', 0, rune(0)),
			NewListItemContinueParser(cmkblocknodes.BulletListType, '-', 2),
		},
		{
			"2. foo",
			listContinuableParser3,
			nil,
			NewListItemContinueParser(cmkblocknodes.OrderedListType, '2', 3),
		},
		{
			"-   ",
			nil,
			NewListContinueParser(cmkblocknodes.BulletListType, '-', 0, rune(0)),
			NewListItemContinueParser(cmkblocknodes.BulletListType, '-', 2),
		},
		{
			"-",
			nil,
			NewListContinueParser(cmkblocknodes.BulletListType, '-', 0, rune(0)),
			NewListItemContinueParser(cmkblocknodes.BulletListType, '-', 2),
		},
		{
			"+ bar",
			listContinuableParser1,
			NewListContinueParser(cmkblocknodes.BulletListType, '+', 0, rune(0)),
			NewListItemContinueParser(cmkblocknodes.BulletListType, '+', 2),
		},
		{"-foo", nil, nil, nil},
		{"+foo", nil, nil, nil},
		{"*foo", nil, nil, nil},
		{"2.foo", nil, nil, nil},
		{"= foo", nil, nil, nil},
		{"1234567890. foo", nil, nil, nil},
		{"-    ", blockparsers.NewParagraphContinueParser(), nil, nil},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.text)
		list := blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser())
		ctx := blockparsers.NewContext(list)
		cursor := ctx.SetCursor(c.text, 1)

		if c.currentContinuableParser != nil {
			list.Add(c.currentContinuableParser, ctx)
		}

		continueParsers := parser.Start(cursor, ctx)

		if c.listContinueParser == nil && c.listItemContinueParser == nil {
			assert.Nil(t, continueParsers, message)
		} else {
			if c.listContinueParser == nil {
				assert.Equal(t, 1, len(continueParsers), message)
				listItemContinueParser = continueParsers[0].(*ListItemContinueParser)
			} else {
				assert.Equal(t, 2, len(continueParsers), message)
				listContinueParser := continueParsers[0].(*ListContinueParser)
				listItemContinueParser = continueParsers[1].(*ListItemContinueParser)

				assert.Equal(t, c.listContinueParser.listType, listContinueParser.listType, message)
				assert.Equal(t, c.listContinueParser.mark, listContinueParser.mark, message)
				assert.Equal(t, c.listContinueParser.isTight, listContinueParser.isTight, message)
				assert.Equal(t, c.listContinueParser.startNumber, listContinueParser.startNumber, message)
				assert.Equal(t, c.listContinueParser.numberSuffix, listContinueParser.numberSuffix, message)

				parser.BeforeAddNode(listItemContinueParser, ctx) // for coverage
			}

			assert.Equal(t, c.listItemContinueParser.listType, listItemContinueParser.listType, message)
			assert.Equal(t, c.listItemContinueParser.mark, listItemContinueParser.mark, message)
			assert.Equal(t, c.listItemContinueParser.minIndent, listItemContinueParser.minIndent, message)
			assert.Equal(t, c.listItemContinueParser.isTight, listItemContinueParser.isTight, message)
		}
	}
}

func Test_NewListContinueParser(t *testing.T) {
	parser := NewListContinueParser(cmkblocknodes.BulletListType, '-', 0, rune(0))

	assert.Equal(t, cmkblocknodes.List, parser.Node().Code)
	assert.Equal(t, cmkblocknodes.BulletListType, parser.listType)
	assert.Equal(t, '-', parser.mark)
	assert.True(t, parser.isTight)
	assert.Equal(t, 0, parser.startNumber)
	assert.Equal(t, rune(0), parser.numberSuffix)
	assert.True(t, parser.IsContainer())
	assert.False(t, parser.CanAddLazyContinuationLine())
	assert.False(t, parser.ShouldParseInlineNodes())

	parser.AddLine("") // for coverage

	parser.ParseInlineNodes(&inlineparsers.TestMainInlineParser{}) // for coverage
}

func Test_ListContinueParser_Continue(t *testing.T) {
	ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))
	cursor := ctx.SetCursor("  foo", 1)
	parser := NewListContinueParser(cmkblocknodes.BulletListType, '-', 0, rune(0))

	assert.Equal(t, blockparsers.Continue, parser.Continue(cursor, ctx))
}

func Test_ListContinueParser_CanAddNode(t *testing.T) {
	cases := []struct {
		newNode                   *ast.Node
		newNodeStartLineNumber    int
		hasFirstChild             bool
		firstChildStartLineNumber int
		oldIsTight                bool
		newIsTight                bool
		result                    bool
	}{
		{newTestBulletListItemNode('-'), 1, false, 0, false, false, true},
		{newTestBulletListItemNode('-'), 1, false, 0, true, true, true},
		{newTestBulletListItemNode('-'), 2, true, 1, true, true, true},
		{newTestBulletListItemNode('-'), 3, true, 1, true, false, true},
		{blocknodes.NewParagraphNode(), 1, false, 0, true, true, false},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d]", index)
		parser := NewListContinueParser(cmkblocknodes.BulletListType, '-', 0, rune(0))

		c.newNode.SetLineNumber(c.newNodeStartLineNumber)
		if c.hasFirstChild {
			firstChild := newTestBulletListItemNode('-')
			firstChild.SetLineNumber(c.firstChildStartLineNumber)
			parser.Node().AddChild(firstChild)
		}
		parser.isTight = c.oldIsTight

		result := parser.CanAddNode(c.newNode)

		assert.Equal(t, c.newIsTight, parser.isTight, message)
		assert.Equal(t, c.result, result, message)
	}
}

func Test_ListContinueParser_Close(t *testing.T) {
	cases := []struct {
		parser           *ListContinueParser
		isTight          bool
		listItem1IsTight bool
		listItem2IsTight bool
		listItem3IsTight bool
		resultIsTight    bool
	}{
		{NewListContinueParser(cmkblocknodes.BulletListType, '-', 0, rune(0)), true, true, true, true, true},
		{NewListContinueParser(cmkblocknodes.BulletListType, '-', 0, rune(0)), true, true, false, true, false},
		{NewListContinueParser(cmkblocknodes.BulletListType, '-', 0, rune(0)), false, true, true, false, false},
		{NewListContinueParser(cmkblocknodes.BulletListType, '-', 0, rune(0)), false, true, false, false, false},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d]", index)
		ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))
		listItem1 := newTestBulletListItemNode(c.parser.mark)
		listItem2 := newTestBulletListItemNode(c.parser.mark)
		listItem3 := newTestBulletListItemNode(c.parser.mark)

		listItem1.Data.(*cmkblocknodes.ListItemData).IsTight = c.listItem1IsTight
		listItem2.Data.(*cmkblocknodes.ListItemData).IsTight = c.listItem2IsTight
		listItem3.Data.(*cmkblocknodes.ListItemData).IsTight = c.listItem3IsTight

		c.parser.Node().AddChild(listItem1)
		c.parser.Node().AddChild(listItem2)
		c.parser.Node().AddChild(listItem3)

		c.parser.isTight = c.isTight

		c.parser.Close(ctx)

		assert.Equal(t, c.resultIsTight, c.parser.Node().Data.(*cmkblocknodes.ListData).IsTight, message)
		assert.Equal(t, c.listItem1IsTight, listItem1.Data.(*cmkblocknodes.ListItemData).IsTight, message)
		assert.Equal(t, c.listItem2IsTight, listItem2.Data.(*cmkblocknodes.ListItemData).IsTight, message)
		assert.Equal(t, c.listItem3IsTight, listItem3.Data.(*cmkblocknodes.ListItemData).IsTight, message)
	}
}

func Test_NewListItemContinueParser(t *testing.T) {
	parser := NewListItemContinueParser(cmkblocknodes.BulletListType, '-', 0)

	assert.Equal(t, cmkblocknodes.ListItem, parser.Node().Code)
	assert.Equal(t, cmkblocknodes.BulletListType, parser.listType)
	assert.Equal(t, '-', parser.mark)
	assert.Equal(t, 0, parser.minIndent)
	assert.True(t, parser.isTight)
	assert.True(t, parser.IsContainer())
	assert.False(t, parser.CanAddLazyContinuationLine())
	assert.False(t, parser.ShouldParseInlineNodes())

	parser.AddLine("") // for coverage

	parser.ParseInlineNodes(&inlineparsers.TestMainInlineParser{}) // for coverage
}

func Test_ListItemContinueParser_Continue(t *testing.T) {
	cases := []struct {
		text          string
		minIndent     int
		hasFirstChild bool
		oldIsTight    bool
		newIsTight    bool
		result        blockparsers.ContinueType
		tail          string
	}{
		{"   ", 2, false, true, true, blockparsers.Discontinue, "   "},
		{"   ", 2, true, true, true, blockparsers.Continue, "   "},
		{"   foo", 2, false, true, true, blockparsers.Continue, " foo"},
		{"  foo", 2, false, true, true, blockparsers.Continue, "foo"},
		{" foo", 2, false, true, true, blockparsers.Discontinue, " foo"},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.text)
		ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))
		cursor := ctx.SetCursor(c.text, 1)
		parser := NewListItemContinueParser(cmkblocknodes.BulletListType, '-', c.minIndent)

		if c.hasFirstChild {
			parser.Node().AddChild(blocknodes.NewParagraphNode())
		}
		parser.isTight = c.oldIsTight

		result := parser.Continue(cursor, ctx)

		assert.Equal(t, c.result, result, message)
		assert.Equal(t, c.newIsTight, parser.isTight, message)
		assert.Equal(t, c.tail, cursor.Tail(), message)
	}
}

func Test_ListItemContinueParser_CanAddNode(t *testing.T) {
	cases := []struct {
		newNode                   *ast.Node
		newNodeStartLineNumber    int
		hasFirstChild             bool
		firstChildStartLineNumber int
		oldIsTight                bool
		newIsTight                bool
		result                    bool
	}{
		{blocknodes.NewParagraphNode(), 1, false, 0, false, false, true},
		{blocknodes.NewParagraphNode(), 1, false, 0, true, true, true},
		{blocknodes.NewParagraphNode(), 2, true, 1, true, true, true},
		{blocknodes.NewParagraphNode(), 3, true, 1, true, false, true},
		{newTestBulletListItemNode('-'), 1, false, 0, true, true, false},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d]", index)
		parser := NewListItemContinueParser(cmkblocknodes.BulletListType, '-', 2)

		c.newNode.SetLineNumber(c.newNodeStartLineNumber)
		if c.hasFirstChild {
			firstChild := blocknodes.NewParagraphNode()
			firstChild.SetLineNumber(c.firstChildStartLineNumber)
			parser.Node().AddChild(firstChild)
		}
		parser.isTight = c.oldIsTight

		result := parser.CanAddNode(c.newNode)

		assert.Equal(t, c.newIsTight, parser.isTight, message)
		assert.Equal(t, c.result, result, message)
	}
}

func Test_ListItemContinueParser_Close(t *testing.T) {
	cases := []struct {
		isTight                  bool
		childNode                *ast.Node
		childNodeStartLineNumber int
		childNodeEndLineNumber   int
		endLineNumber            int
	}{
		{true, nil, 0, 0, 0},
		{true, blocknodes.NewParagraphNode(), 1, 3, 3},
		{false, nil, 0, 0, 0},
		{false, blocknodes.NewParagraphNode(), 1, 3, 3},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d]", index)
		parser := NewListItemContinueParser(cmkblocknodes.BulletListType, '-', 0)
		parser.isTight = c.isTight
		ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))

		if c.childNode != nil {
			c.childNode.SetLineNumber(c.childNodeStartLineNumber)
			c.childNode.SetLineNumber(c.childNodeEndLineNumber)
			parser.Node().AddChild(c.childNode)
		}

		parser.Close(ctx)

		assert.Equal(t, c.isTight, parser.Node().Data.(*cmkblocknodes.ListItemData).IsTight, message)
		assert.Equal(t, c.endLineNumber, parser.Node().EndLineNumber, message)
	}
}

func newTestBulletListItemNode(mark rune) *ast.Node {
	return cmkblocknodes.NewListItemNode(cmkblocknodes.BulletListType, mark)
}

func Test_CommonMarkRenderParagraphTagDecisionMaker_ShouldRender(t *testing.T) {
	decisionMaker := &CommonMarkRenderParagraphTagDecisionMaker{}

	node1 := cmkblocknodes.NewListNode(cmkblocknodes.BulletListType, '-', 1, rune(0))
	node11 := cmkblocknodes.NewListItemNode(cmkblocknodes.BulletListType, '-')
	node12 := blocknodes.NewParagraphNode()
	node1.AddChild(node11)
	node11.AddChild(node12)

	for _, isTight := range []bool{true, false} {
		node1.Data.(*cmkblocknodes.ListData).IsTight = isTight

		assert.Equal(t, !isTight, decisionMaker.ShouldRender(node12))
	}

	// test for `n.Parent != nil`
	node2 := cmkblocknodes.NewBlockquoteNode()
	node21 := blocknodes.NewParagraphNode()
	node2.AddChild(node21)

	assert.Equal(t, true, decisionMaker.ShouldRender(node21))

	// test for `n.Parent != nil && n.Parent.Parent != nil`
	node3 := cmkblocknodes.NewBlockquoteNode()
	node31 := cmkblocknodes.NewBlockquoteNode()
	node32 := blocknodes.NewParagraphNode()
	node3.AddChild(node31)
	node31.AddChild(node32)

	assert.Equal(t, true, decisionMaker.ShouldRender(node32))
}
