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

func Test_FencedCodeStartParser_Start(t *testing.T) {
	parser := NewFencedCodeStartParser()
	cases := []struct {
		text         string
		isNil        bool
		minMarkCount int
		language     string
		info         string
	}{
		{"```foobar", false, 3, "foobar", ""},
		{"``````foobar", false, 6, "foobar", ""},
		{"   ```foobar", false, 3, "foobar", ""},
		{"   ```   \t\tfoo bar\t\t   ", false, 3, "foo", "bar"},
		{"   ```   \t\tfoo bar\t\t   ", false, 3, "foo", "bar"},
		{"~~~ foo `bar`", false, 3, "foo", "`bar`"},
		{"``` foo ~bar~", false, 3, "foo", "~bar~"},
		{"``` foo `bar` ", true, 3, "", ""},
		{"``foobar", true, 2, "", ""},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.text)
		ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))
		cursor := ctx.SetCursor(c.text, 1)
		indent := cursor.Indent()
		result := parser.Start(cursor, ctx)

		if c.isNil {
			assert.Nil(t, result, message)
		} else if result == nil {
			assert.NotNil(t, result, message)
		} else {
			assert.Equal(t, 1, len(result), message)

			continueParser := result[0].(*FencedCodeContinueParser)
			nodeData := continueParser.Node().Data.(*cmkblocknodes.FencedCodeData)

			assert.NotNil(t, result, message)
			assert.Equal(t, indent, continueParser.indent, message)
			assert.Equal(t, c.minMarkCount, continueParser.minMarkCount, message)
			assert.Equal(t, c.language, nodeData.Language, message)
			assert.Equal(t, c.info, nodeData.Info, message)
			assert.Equal(t, 0, len(continueParser.lines), message)

			parser.BeforeAddNode(continueParser, ctx) // for coverage
		}
	}
}

func Test_NewFencedCodeContinueParser(t *testing.T) {
	for _, mark := range []rune{'`', '~'} {
		parser := NewFencedCodeContinueParser(mark, "go {info:123}", 0, 3)
		ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))
		ctx.SetCursor(strings.Repeat(string(mark), 3), 1)

		assert.Equal(t, cmkblocknodes.FencedCode, parser.Node().Code)
		assert.Equal(t, "go", parser.Node().Data.(*cmkblocknodes.FencedCodeData).Language)
		assert.Equal(t, "{info:123}", parser.Node().Data.(*cmkblocknodes.FencedCodeData).Info)
		assert.Equal(t, 0, parser.indent)
		assert.Equal(t, 3, parser.minMarkCount)
		assert.Equal(t, 0, len(parser.lines))
		assert.False(t, parser.IsContainer())
		assert.False(t, parser.CanAddLazyContinuationLine())
		assert.False(t, parser.ShouldParseInlineNodes())
		assert.False(t, parser.CanAddNode(nil))

		parser.ParseInlineNodes(&inlineparsers.TestMainInlineParser{}) // for coverage
	}
}

func Test_FencedCodeContinueParser_Continue(t *testing.T) {
	cases := []struct {
		text         string
		mark         rune
		indent       int
		minMarkCount int
		line         string
		continueType blockparsers.ContinueType
	}{
		{"foobar", '`', 0, 3, "foobar", blockparsers.Continue},
		{"`````", '`', 0, 6, "`````", blockparsers.Continue},
		{"```foobar", '`', 0, 3, "```foobar", blockparsers.Continue},
		{"     foobar", '`', 0, 3, "     foobar", blockparsers.Continue},
		{"     foobar", '`', 3, 3, "  foobar", blockparsers.Continue},
		{"```", '`', 0, 3, "", blockparsers.Close},
		{"``````", '`', 0, 3, "", blockparsers.Close},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.text)
		ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))
		cursor := ctx.SetCursor(c.text, 1)
		continueParser := NewFencedCodeContinueParser(c.mark, "", c.indent, c.minMarkCount)
		continueType := continueParser.Continue(cursor, ctx)

		assert.Equal(t, c.continueType, continueType, message)
	}
}

func Test_FencedCodeContinueParser_Close(t *testing.T) {
	cases := []struct {
		lines []string
		text  string
	}{
		{[]string{"```", "FencedCode Block"}, "FencedCode Block\n"},
		{[]string{"```", "FencedCode Block", "Line 2"}, "FencedCode Block\nLine 2\n"},
		{[]string{"```"}, ""},
		{[]string{}, ""},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, strings.Join(c.lines, "\n"))
		ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))
		ctx.SetCursor("```", len(c.lines)+1)
		continueParser := NewFencedCodeContinueParser('`', "", 0, 3)

		for _, line := range c.lines {
			continueParser.AddLine(line)
		}

		continueParser.Close(ctx)

		assert.Equal(t, c.text, continueParser.Node().Text, message)
	}
}
