package cmkblockparsers

import (
	"fmt"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/blockparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"

	"github.com/stretchr/testify/assert"
)

func Test_AtxHeadingStartParser_Start(t *testing.T) {
	parser := NewAtxHeadingStartParser()
	cases := []struct {
		content       string
		isNil         bool
		level         int
		inlineContent string
		cursorIndex   int
	}{
		{"# ATX Heading", false, 1, "ATX Heading", 13},
		{"#\tATX Heading", false, 1, "ATX Heading", 14},
		{"# \t ATX Heading", false, 1, "ATX Heading", 16},
		{"## ATX Heading", false, 2, "ATX Heading", 14},
		{"### ATX Heading", false, 3, "ATX Heading", 15},
		{"#### ATX Heading", false, 4, "ATX Heading", 16},
		{"##### ATX Heading", false, 5, "ATX Heading", 17},
		{"###### ATX Heading", false, 6, "ATX Heading", 17},
		{"# ATX Heading \t ", false, 1, "ATX Heading", 17},
		{"# \t ", false, 1, "", 5},
		{"# ATX Heading \t ### \t ", false, 1, "ATX Heading", 24},
		{"## ATX Heading ## ### \t ", false, 2, "ATX Heading ##", 25},
		{"# \t ### \t ", false, 1, "", 12},
		{"##ATX Heading", true, 0, "", 1},
		{"####### ATX Heading", true, 0, "", 1},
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

			continueParser := result[0].(*AtxHeadingContinueParser)

			assert.Equal(t, c.level, continueParser.Node().Data.(*cmkblocknodes.HeadingData).Level, message)
			assert.Equal(t, c.inlineContent, continueParser.content, message)

			parser.BeforeAddNode(continueParser, ctx) // for coverage
		}
	}
}

func Test_NewAtxHeadingContinueParser(t *testing.T) {
	content := "ATX headings"
	parser := NewAtxHeadingContinueParser('#', 2, content)
	ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))
	cursor := ctx.SetCursor("## ATX headings", 1)

	assert.Equal(t, cmkblocknodes.Heading, parser.Node().Code)
	assert.Equal(t, '#', parser.Node().Mark)
	assert.Equal(t, 2, parser.Node().Data.(*cmkblocknodes.HeadingData).Level)
	assert.Equal(t, content, parser.content)
	assert.False(t, parser.IsContainer())
	assert.False(t, parser.CanAddLazyContinuationLine())
	assert.True(t, parser.ShouldParseInlineNodes())
	assert.Equal(t, blockparsers.Discontinue, parser.Continue(cursor, ctx))
	assert.False(t, parser.CanAddNode(nil))

	parser.AddLine("") // for coverage

	parser.Close(ctx) // for coverage
}

func Test_AtxHeadingContinueParser_ParseInlineNodes(t *testing.T) {
	mainInlineParser := &inlineparsers.TestMainInlineParser{}

	parser := NewAtxHeadingContinueParser('#', 3, "FooBar")
	parser.ParseInlineNodes(mainInlineParser)

	assert.Equal(t, "FooBar", parser.Node().FirstChild.Text)
}
