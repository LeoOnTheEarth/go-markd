package blockparsers

import (
	"fmt"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"

	"github.com/stretchr/testify/assert"
)

func Test_CodeStartParser_Start(t *testing.T) {
	cases := []struct {
		line                    string
		isPreviousNodeParagraph bool
		isReturnNil             bool
		cursorIndex             int
		cursorChar              rune
	}{
		{"    foobar", false, false, 4, 'f'},
		{"    foobar", true, true, 0, ' '},
		{"foobar", false, true, 0, 'f'},
		{" ", false, true, 0, ' '},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.line)
		list := NewContinueParserList(NewDocumentContinueParser())
		ctx := NewContext(list)
		cursor := ctx.SetCursor(c.line, 1)
		parser := NewCodeStartParser()

		if c.isPreviousNodeParagraph {
			list.Add(NewParagraphContinueParser(), ctx)
		}

		r := parser.Start(cursor, ctx)
		parser.BeforeAddNode(nil, ctx)

		if c.isReturnNil {
			assert.Nil(t, r, message)
		} else {
			assert.NotNil(t, r, message)
		}
		assert.Equal(t, c.cursorIndex, cursor.Index(), message)
		assert.Equal(t, c.cursorChar, cursor.Current(), message)
	}
}

func Test_CodeContinueParser_Properties(t *testing.T) {
	parser := NewCodeContinueParser()

	assert.Equal(t, blocknodes.IndentedCode, parser.Node().Code)
	assert.False(t, parser.IsContainer())
	assert.False(t, parser.CanAddLazyContinuationLine())
	assert.False(t, parser.ShouldParseInlineNodes())
	assert.False(t, parser.CanAddNode(nil))

	parser.ParseInlineNodes(nil) // for coverage
}

func Test_CodeContinueParser_Continue(t *testing.T) {
	cases := []struct {
		line        string
		result      ContinueType
		cursorIndex int
		cursorChar  rune
	}{
		{"    foobar", Continue, 4, 'f'},
		{"\tfoobar", Continue, 1, 'f'},
		{" \t foobar", Continue, 2, ' '},
		{" ", Continue, 1, rune(0)},
		{"foobar", Discontinue, 0, 'f'},
		{"   foobar", Discontinue, 0, ' '},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.line)
		parser := NewCodeContinueParser()
		ctx := NewContext(NewContinueParserList(NewDocumentContinueParser()))
		cursor := ctx.SetCursor(c.line, 2)

		assert.Equal(t, c.result, parser.Continue(cursor, ctx), message)
		assert.Equal(t, c.cursorIndex, cursor.Index(), message)
		assert.Equal(t, c.cursorChar, cursor.Current(), message)
	}
}

func Test_CodeContinueParser_AddLine(t *testing.T) {
	lines := []string{"line1 *foo*", "line2 __bar__", "line3 [foobar](/url)"}
	parser := NewCodeContinueParser()

	for _, line := range lines {
		parser.AddLine(line)
	}

	for index, line := range lines {
		assert.Equal(t, line, parser.lines[index])
	}
}

func Test_CodeContinueParser_Close(t *testing.T) {
	cases := []struct {
		lines    []string
		nodeText string
	}{
		{[]string{"foobar"}, "foobar"},
		{[]string{"foo", "bar"}, "foo\nbar"},
		{[]string{"foo", "bar", "   ", "\t"}, "foo\nbar"},
		{[]string{"   ", "\t"}, ""},
		{[]string{}, ""},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.lines)
		parser := NewCodeContinueParser()
		ctx := NewContext(NewContinueParserList(NewDocumentContinueParser()))

		for _, line := range c.lines {
			parser.AddLine(line)
		}

		parser.Close(ctx)

		assert.Equal(t, c.nodeText, parser.Node().Text, message)
	}
}
