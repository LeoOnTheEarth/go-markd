package cmkblockparsers

import (
	"fmt"
	"strings"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/blockparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"

	"github.com/stretchr/testify/assert"
)

func Test_ThematicBreakStartParser_Start(t *testing.T) {
	parser := NewThematicBreakStartParser()
	cases := []struct {
		content     string
		isNil       bool
		mark        rune
		cursorIndex int
	}{
		{"--- \t ", false, '-', 6},
		{"- -\t- ", false, '-', 6},
		{"--- \t ---", false, '-', 9},
		{"- -\t- -\t- ", false, '-', 10},
		{"___ \t ", false, '_', 6},
		{"_ _\t_ ", false, '_', 6},
		{"___ \t ___", false, '_', 9},
		{"_ _\t_ _\t_ ", false, '_', 10},
		{"*** \t ", false, '*', 6},
		{"* *\t* ", false, '*', 6},
		{"*** \t ***", false, '*', 9},
		{"* *\t* *\t* ", false, '*', 10},
		{"===", true, 0, 0},
		{"--- ___", true, 0, 0},
		{"-- \t ", true, 0, 0},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))
		cursor := ctx.SetCursor(c.content, 1)
		result := parser.Start(cursor, ctx)

		if c.isNil {
			assert.Nil(t, result, message)
		} else if result == nil {
			assert.NotNil(t, result, message)
		} else {
			assert.Equal(t, 1, len(result), message)

			continueParser, ok := result[0].(*ThematicBreakContinueParser)

			assert.True(t, ok, message)
			assert.Equal(t, cmkblocknodes.ThematicBreak, continueParser.Node().Code, message)
			assert.Equal(t, c.mark, continueParser.Node().Mark, message)
			assert.Equal(t, c.cursorIndex, cursor.Index(), message)

			parser.BeforeAddNode(continueParser, ctx) // for coverage
		}
	}
}

func Test_NewThematicBreakContinueParser(t *testing.T) {
	for _, mark := range []rune{'-', '_', '*'} {
		parser := NewThematicBreakContinueParser(mark)
		ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))
		cursor := ctx.SetCursor(strings.Repeat(string(mark), 3), 1)

		assert.Equal(t, cmkblocknodes.ThematicBreak, parser.Node().Code)
		assert.False(t, parser.IsContainer())
		assert.False(t, parser.CanAddLazyContinuationLine())
		assert.False(t, parser.ShouldParseInlineNodes())
		assert.Equal(t, blockparsers.Discontinue, parser.Continue(cursor, ctx))
		assert.False(t, parser.CanAddNode(nil))

		parser.AddLine("") // for coverage

		parser.Close(ctx) // for coverage

		parser.ParseInlineNodes(&inlineparsers.TestMainInlineParser{}) // for coverage
	}
}
