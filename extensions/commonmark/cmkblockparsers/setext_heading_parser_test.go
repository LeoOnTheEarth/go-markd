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

func Test_SetextHeadingStartParser_Start(t *testing.T) {
	parser := NewSetextHeadingStartParser()
	cases := []struct {
		content          string
		paragraphContent string
		isNil            bool
		mark             rune
		level            int
		inlineContent    string
		cursorIndex      int
	}{
		{"= \t ", "Setext Heading", false, '=', 1, "Setext Heading", 4},
		{"=== \t ", "Setext Heading", false, '=', 1, "Setext Heading", 6},
		{"- \t ", "Setext Heading", false, '-', 2, "Setext Heading", 4},
		{"--- \t ", "Setext Heading", false, '-', 2, "Setext Heading", 6},
		{"=== \t ", "[T]: /url\nSetext Heading", false, '=', 1, "Setext Heading", 6},
		{"--- \t ", "[T]: /url\nSetext Heading", false, '-', 2, "Setext Heading", 6},
		{"===", "", true, 0, 0, "", 0},
		{"---", "", true, 0, 0, "", 0},
		{"~~~", "Setext Heading", true, 0, 0, "", 0},
		{"=== = =", "Setext Heading", true, 0, 0, "", 0},
		{"=== -", "Setext Heading", true, 0, 0, "", 0},
		{"=== \t ", "[T]: /url\n[T2]: /url2", true, 0, 0, "", 0},
		{"--- \t ", "[T]: /url\n[T2]: /url2", true, 0, 0, "", 0},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))
		cursor := ctx.SetCursor(c.content, 1)

		if c.paragraphContent != "" {
			paragraphContinueParser := blockparsers.NewParagraphContinueParser()
			for _, line := range strings.Split(c.paragraphContent, "\n") {
				paragraphContinueParser.AddLine(line)
			}

			ctx.ContinueParserList().Add(paragraphContinueParser, ctx)
		}

		result := parser.Start(cursor, ctx)

		if c.isNil {
			assert.Nil(t, result, message)
		} else if result == nil {
			assert.NotNil(t, result, message)
		} else {
			assert.Equal(t, 1, len(result), message)

			continueParser, ok := result[0].(*SetextHeadingContinueParser)

			assert.True(t, ok, message)
			assert.Equal(t, cmkblocknodes.Heading, continueParser.Node().Code, message)
			assert.Equal(t, c.mark, continueParser.Node().Mark, message)
			assert.Equal(t, c.level, continueParser.Node().Data.(*cmkblocknodes.HeadingData).Level, message)
			assert.Equal(t, c.inlineContent, continueParser.content, message)
			assert.Equal(t, c.cursorIndex, cursor.Index(), message)

			parser.BeforeAddNode(continueParser, ctx) // for coverage
		}
	}
}

func Test_NewSetextHeadingContinueParser(t *testing.T) {
	for index, mark := range []rune{'=', '-'} {
		content := "Setext Heading"
		level := index + 1
		parser := NewSetextHeadingContinueParser(mark, level, content)
		ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))
		cursor := ctx.SetCursor(strings.Repeat(string(mark), 3), 2)

		assert.Equal(t, cmkblocknodes.Heading, parser.Node().Code)
		assert.Equal(t, content, parser.content)
		assert.False(t, parser.IsContainer())
		assert.False(t, parser.CanAddLazyContinuationLine())
		assert.True(t, parser.ShouldParseInlineNodes())
		assert.Equal(t, blockparsers.Discontinue, parser.Continue(cursor, ctx))
		assert.False(t, parser.CanAddNode(nil))

		parser.AddLine("") // for coverage

		parser.Close(ctx) // for coverage
	}
}

func Test_SetextHeadingContinueParser_ParseInlineNodes(t *testing.T) {
	mainInlineParser := &inlineparsers.TestMainInlineParser{}

	parser := NewSetextHeadingContinueParser('=', 1, "FooBar")
	parser.ParseInlineNodes(mainInlineParser)

	assert.Equal(t, "FooBar", parser.Node().FirstChild.Text)
}
