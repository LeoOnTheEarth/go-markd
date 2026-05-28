package cmkblockparsers

import (
	"fmt"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/blockparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"

	"github.com/stretchr/testify/assert"
)

func Test_BlockquoteStartParser_Start(t *testing.T) {
	parser := NewBlockquoteStartParser()
	cases := []struct {
		content      string
		advance      int
		advanceSpace int
		isNil        bool
		cursorIndex  int
	}{
		{"> Blockquote", 0, 0, false, 2},
		{">   Blockquote", 0, 0, false, 2},
		{">\t Blockquote", 0, 0, false, 1},
		{"> > Blockquote", 1, 1, false, 4},
		{">\t > Blockquote", 1, 1, false, 5},
		{"> Blockquote", 1, 1, true, 2},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))
		cursor := ctx.SetCursor(c.content, 1)
		cursor.Advance(c.advance)
		cursor.AdvanceSpaces(c.advanceSpace)
		result := parser.Start(cursor, ctx)

		if c.isNil {
			assert.Nil(t, result, message)
		} else if result == nil {
			assert.NotNil(t, result, message)
		} else {
			assert.Equal(t, 1, len(result), message)

			continueParser, ok := result[0].(*BlockquoteContinueParser)

			assert.True(t, ok, message)
			assert.Equal(t, cmkblocknodes.BlockQuote, continueParser.Node().Code, message)

			parser.BeforeAddNode(continueParser, ctx) // for coverage
		}
	}
}

func Test_NewBlockquoteContinueParser(t *testing.T) {
	parser := NewBlockquoteContinueParser()
	ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))

	assert.Equal(t, cmkblocknodes.BlockQuote, parser.Node().Code)
	assert.True(t, parser.IsContainer())
	assert.False(t, parser.CanAddLazyContinuationLine())
	assert.False(t, parser.ShouldParseInlineNodes())
	assert.True(t, parser.CanAddNode(nil))

	parser.AddLine("") // for coverage

	parser.Close(ctx) // for coverage

	parser.ParseInlineNodes(&inlineparsers.TestMainInlineParser{}) // for coverage
}

func Test_BlockquoteContinueParser_Continue(t *testing.T) {
	cases := []struct {
		content      string
		advance      int
		advanceSpace int
		result       blockparsers.ContinueType
		cursorIndex  int
	}{
		{"> > Blockquote", 1, 1, blockparsers.Continue, 4},
		{">\t > Blockquote", 1, 1, blockparsers.Continue, 5},
		{">\t >\t Blockquote", 1, 1, blockparsers.Continue, 4},
		{"> Blockquote", 1, 1, blockparsers.Discontinue, 2},
		{">\t Blockquote", 1, 1, blockparsers.Discontinue, 1},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))
		cursor := ctx.SetCursor(c.content, 1)
		cursor.Advance(c.advance)
		cursor.AdvanceSpaces(c.advanceSpace)
		parser := NewBlockquoteContinueParser()

		result := parser.Continue(cursor, ctx)

		assert.Equal(t, c.result, result, message)
		assert.Equal(t, c.cursorIndex, cursor.Index(), message)

		if result == blockparsers.Continue {
			assert.Equal(t, 1, parser.Node().StartLineNumber, message)
			assert.Equal(t, 1, parser.Node().EndLineNumber, message)
		}
	}
}
