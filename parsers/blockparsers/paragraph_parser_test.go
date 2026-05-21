package blockparsers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"

	"github.com/stretchr/testify/assert"
)

func Test_ParagraphContinueParser_Properties(t *testing.T) {
	parser := NewParagraphContinueParser()

	assert.Equal(t, blocknodes.Paragraph, parser.Node().Code)
	assert.False(t, parser.IsContainer())
	assert.True(t, parser.CanAddLazyContinuationLine())
	assert.False(t, parser.CanAddNode(nil))
}

func Test_ParagraphContinueParser_ShouldParseInlineNodes(t *testing.T) {
	parser := NewParagraphContinueParser()

	assert.False(t, parser.ShouldParseInlineNodes())

	parser.AddLine("line1")

	assert.True(t, parser.ShouldParseInlineNodes())
}

func Test_ParagraphContinueParser_Continue(t *testing.T) {
	cases := []struct {
		line   string
		result ContinueType
	}{
		{"", Discontinue},
		{"   ", Discontinue},
		{" \t foobar", Continue},
		{"  foobar", Continue},
	}

	for _, c := range cases {
		parser := NewParagraphContinueParser()
		ctx := NewContext(NewContinueParserList(NewDocumentContinueParser()))
		cursor := ctx.SetCursor(c.line, 1)

		assert.Equal(t, c.result, parser.Continue(cursor, ctx))
		assert.Equal(t, 0, len(parser.lines))
	}
}

func Test_ParagraphContinueParser_AddLine(t *testing.T) {
	cases := []struct {
		line         string
		hasFirstLine bool
		firstLine    string
	}{
		{"  foobar", true, "foobar"},
		{" \t foobar", true, "foobar"},
		{"", false, ""},
	}

	for _, c := range cases {
		parser := NewParagraphContinueParser()
		parser.AddLine(c.line)

		if c.hasFirstLine {
			assert.Equal(t, 1, len(parser.lines))
			assert.Equal(t, c.firstLine, parser.lines[0])
		} else {
			assert.Equal(t, 0, len(parser.lines))
		}
	}
}

func Test_ParagraphContinueParser_PopLine(t *testing.T) {
	parser := NewParagraphContinueParser()

	assert.Equal(t, "", parser.PopLine())

	parser.AddLine("line1")
	parser.Node().SetLineNumber(1)
	parser.AddLine("line2")
	parser.Node().SetLineNumber(2)
	parser.AddLine("line3")
	parser.Node().SetLineNumber(3)

	assert.Equal(t, 3, len(parser.lines))
	assert.Equal(t, 3, parser.Node().EndLineNumber)
	assert.Equal(t, "line3", parser.PopLine())
	assert.Equal(t, 2, len(parser.lines))
	assert.Equal(t, 2, parser.Node().EndLineNumber)
	assert.Equal(t, "line2", parser.PopLine())
	assert.Equal(t, 1, len(parser.lines))
	assert.Equal(t, 1, parser.Node().EndLineNumber)
	assert.Equal(t, "line1", parser.PopLine())
	assert.Equal(t, 0, len(parser.lines))
	assert.Equal(t, 0, parser.Node().EndLineNumber)
	assert.Equal(t, "", parser.PopLine())
}

func Test_ParagraphContinueParser_LastLine(t *testing.T) {
	parser := NewParagraphContinueParser()

	assert.Equal(t, "", parser.LastLine())

	parser.AddLine("line1")
	parser.Node().SetLineNumber(1)
	parser.AddLine("line2")
	parser.Node().SetLineNumber(2)
	parser.AddLine("line3")
	parser.Node().SetLineNumber(3)

	assert.Equal(t, 3, len(parser.lines))
	assert.Equal(t, 3, parser.Node().EndLineNumber)
	assert.Equal(t, "line3", parser.LastLine())
	parser.PopLine()
	assert.Equal(t, 2, len(parser.lines))
	assert.Equal(t, 2, parser.Node().EndLineNumber)
	assert.Equal(t, "line2", parser.LastLine())
	parser.PopLine()
	assert.Equal(t, 1, len(parser.lines))
	assert.Equal(t, 1, parser.Node().EndLineNumber)
	assert.Equal(t, "line1", parser.LastLine())
	parser.PopLine()
	assert.Equal(t, 0, len(parser.lines))
	assert.Equal(t, 0, parser.Node().EndLineNumber)
	assert.Equal(t, "", parser.LastLine())
}

func Test_ParagraphContinueParser_Close(t *testing.T) {
	cases := []struct {
		lines           []string
		resultLines     []string
		firstNodeIsNull bool
	}{
		{[]string{"foobar"}, []string{"foobar"}, false},
		{[]string{"[T]: /url   ", "foobar"}, []string{"foobar"}, false},
		{[]string{"[T]: ", "/url", "foobar"}, []string{"foobar"}, false},
		{[]string{"[T]: /url   ", "[T]: /url2 ", "foobar"}, []string{"foobar"}, false},
		{[]string{"[T]: /url   "}, []string{}, true},
		{[]string{"[T]: /url   ", "[T]: /url2 "}, []string{}, true},
		{[]string{}, []string{}, true},
	}

	for _, c := range cases {
		parser := NewParagraphContinueParser()
		list := NewContinueParserList(NewDocumentContinueParser())
		ctx := NewContext(list)

		if len(c.lines) > 0 {
			ctx.SetCursor(c.lines[0], 1)
		} else {
			ctx.SetCursor("", 1)
		}

		list.Add(parser, ctx)
		parentNode := parser.Node().Parent

		for _, line := range c.lines {
			parser.AddLine(line)
		}

		parser.Close(ctx)

		assert.Equal(t, c.resultLines, parser.lines)

		if c.firstNodeIsNull {
			assert.Nil(t, parentNode.FirstChild)
		} else {
			assert.Equal(t, blocknodes.Paragraph, parentNode.FirstChild.Code)
		}
	}
}

func Test_ParagraphContinueParser_ParseInlineNodes(t *testing.T) {
	mainInlineParser := &inlineparsers.TestMainInlineParser{}
	parser := NewParagraphContinueParser()

	parser.AddLine("line1")
	parser.ParseInlineNodes(mainInlineParser)

	assert.Equal(t, inlinenodes.Text, parser.node.FirstChild.Code)
	assert.Equal(t, "line1", parser.node.FirstChild.Text)
}
