package gfmblockparsers

import (
	"fmt"
	"strings"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/extensions/gfm/gfmblocknodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/blockparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"

	"github.com/stretchr/testify/assert"
)

const (
	center = gfmblocknodes.TableAlignCenter
	left   = gfmblocknodes.TableAlignLeft
	right  = gfmblocknodes.TableAlignRight
)

func Test_TableStartParser_Start(t *testing.T) {
	parser := NewTableStartParser()
	cases := []struct {
		line             string
		paragraphContent string
		isNil            bool
		aligns           []gfmblocknodes.TableAlign
		headCells        []string
		cursorIndex      int
	}{
		{"-|-", "foo|bar", false, []gfmblocknodes.TableAlign{left, left}, []string{"foo", "bar"}, 3},
		{":-|-:", "foo|bar", false, []gfmblocknodes.TableAlign{left, right}, []string{"foo", "bar"}, 5},
		{":-:|:-:", "foo|bar", false, []gfmblocknodes.TableAlign{center, center}, []string{"foo", "bar"}, 7},
		{"-:|:-:", "foo|bar", false, []gfmblocknodes.TableAlign{right, center}, []string{"foo", "bar"}, 6},
		{":-|:-:", "foo|bar", false, []gfmblocknodes.TableAlign{left, center}, []string{"foo", "bar"}, 6},
		{"-|-", "paragraph\nfoo|bar", false, []gfmblocknodes.TableAlign{left, left}, []string{"foo", "bar"}, 3},
		{"-|-", "", true, nil, nil, 0},
		{"!-|-", "", true, nil, nil, 0},

		// invalid align
		{"- -|-", "foo|bar", true, nil, nil, 0},
		{`|-|-\\|`, "foo|bar", true, nil, nil, 0},
		{`-|- -`, "foo|bar", true, nil, nil, 0},

		// invalid head cell amount
		{"-|-", "foo|bar|123", true, nil, nil, 0},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d][%q %q]", index, c.paragraphContent, c.line)
		lineNumber := 1
		ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))
		cursor := ctx.SetCursor(c.line, lineNumber)

		if c.paragraphContent != "" {
			paragraphContinueParser := blockparsers.NewParagraphContinueParser()
			for _, line := range strings.Split(c.paragraphContent, "\n") {
				paragraphContinueParser.AddLine(line)
				lineNumber++
			}

			ctx.ContinueParserList().Add(paragraphContinueParser, ctx)
		}

		continueParsers := parser.Start(cursor, ctx)

		if c.isNil {
			assert.Nil(t, continueParsers, message)
		} else if continueParsers == nil {
			assert.NotNil(t, continueParsers, message)
		} else {
			continueParser := continueParsers[0].(*TableContinueParser)

			assert.Equal(t, 1, len(continueParsers), message)
			assert.Equal(t, gfmblocknodes.Table, continueParser.Node().Code, message)
			assert.Equal(t, c.aligns, continueParser.aligns)
			assert.Equal(t, c.headCells, continueParser.headCells)

			parser.BeforeAddNode(continueParser, ctx) // for coverage
		}

		assert.Equal(t, c.cursorIndex, cursor.Index())
	}
}

func Test_TableStartParser_parseAligns(t *testing.T) {
	parser := NewTableStartParser()
	cases := []struct {
		line   string
		aligns []gfmblocknodes.TableAlign
	}{
		{":-:|---", []gfmblocknodes.TableAlign{center, left}},
		{"|-:|-|:-|", []gfmblocknodes.TableAlign{right, left, left}},
		{"---", []gfmblocknodes.TableAlign{left}},
		{"|---", []gfmblocknodes.TableAlign{left}},
		{"---|", []gfmblocknodes.TableAlign{left}},
		{`:-:|---\|`, nil},
		{`:-:\|---|`, nil},
		{"- -", nil},
		{":-:|- -", nil},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.line)
		aligns := parser.parseAligns(c.line)

		assert.Equal(t, c.aligns, aligns, message)
	}
}

func Test_TableStartParser_parseAlign(t *testing.T) {
	parser := NewTableStartParser()
	cases := []struct {
		line  string
		ok    bool
		align gfmblocknodes.TableAlign
	}{
		{":-:", true, center},
		{":-", true, left},
		{"-:", true, right},
		{"-", true, left},
		{":----:", true, center},
		{":----", true, left},
		{"----:", true, right},
		{"----", true, left},
		{":", false, center},
		{"::", false, center},
		{":   :", false, center},
		{":- -", false, left},
		{":- -:", false, center},
		{"- -:", false, right},
		{"- -", false, left},
		{"-_-", false, left},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.line)
		ok, align := parser.parseAlign(c.line)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.align, align, message)
	}
}

func Test_NewTableContinueParser(t *testing.T) {
	parser := NewTableContinueParser([]gfmblocknodes.TableAlign{left, right}, []string{"foo", "bar"})
	ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))
	ctx.SetCursor("123|456", 3)

	assert.Equal(t, gfmblocknodes.Table, parser.Node().Code)
	assert.Equal(t, 2, parser.Node().Data.(*gfmblocknodes.TableData).ColumnCount)
	assert.Equal(t, []gfmblocknodes.TableAlign{left, right}, parser.Node().Data.(*gfmblocknodes.TableData).Aligns)
	assert.False(t, parser.IsContainer())
	assert.True(t, parser.CanAddLazyContinuationLine())
	assert.True(t, parser.ShouldParseInlineNodes())
	assert.False(t, parser.CanAddNode(nil))

	parser.Close(ctx) // for coverage
}

func Test_TableContinueParser_Continue(t *testing.T) {
	parser := NewTableContinueParser([]gfmblocknodes.TableAlign{left, right}, []string{"foo", "bar"})
	ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))

	ctx.SetCursor("123|456", 3)
	assert.Equal(t, blockparsers.Continue, parser.Continue(ctx.Cursor(), ctx))

	ctx.SetCursor("123", 3)
	assert.Equal(t, blockparsers.Discontinue, parser.Continue(ctx.Cursor(), ctx))

	ctx.SetCursor("> foobar", 3)
	assert.Equal(t, blockparsers.Discontinue, parser.Continue(ctx.Cursor(), ctx))
}

func Test_TableContinueParser_AddLine(t *testing.T) {
	parser := NewTableContinueParser([]gfmblocknodes.TableAlign{left, right}, []string{"foo", "bar"})

	parser.AddLine("123|456")
	assert.Equal(t, 1, len(parser.bodyCells))
	assert.Equal(t, 2, len(parser.bodyCells[0]))
	assert.Equal(t, "123", parser.bodyCells[0][0])
	assert.Equal(t, "456", parser.bodyCells[0][1])

	parser.AddLine("")
	assert.Equal(t, 1, len(parser.bodyCells))
	assert.Equal(t, 2, len(parser.bodyCells[0]))
	assert.Equal(t, "123", parser.bodyCells[0][0])
	assert.Equal(t, "456", parser.bodyCells[0][1])

	parser.AddLine("foo|bar")
	assert.Equal(t, 2, len(parser.bodyCells))
	assert.Equal(t, 2, len(parser.bodyCells[1]))
	assert.Equal(t, "foo", parser.bodyCells[1][0])
	assert.Equal(t, "bar", parser.bodyCells[1][1])

	parser.AddLine("foobar")
	assert.Equal(t, 3, len(parser.bodyCells))
	assert.Equal(t, 1, len(parser.bodyCells[2]))
	assert.Equal(t, "foobar", parser.bodyCells[2][0])

	parser.AddLine("foo|bar|123")
	assert.Equal(t, 4, len(parser.bodyCells))
	assert.Equal(t, 3, len(parser.bodyCells[3]))
	assert.Equal(t, "foo", parser.bodyCells[3][0])
	assert.Equal(t, "bar", parser.bodyCells[3][1])
	assert.Equal(t, "123", parser.bodyCells[3][2])
}

func Test_TableContinueParser_ParseInlineNodes(t *testing.T) {
	mainInlineParser := &inlineparsers.TestMainInlineParser{}
	parser := NewTableContinueParser([]gfmblocknodes.TableAlign{left, center, right}, []string{"foo", "123", "bar"})
	node := parser.Node()

	parser.AddLine("cell11|cell12|cell13")
	parser.AddLine("cell21|cell22")
	parser.AddLine("cell31")
	parser.AddLine("cell41|cell42|cell43|cell44")
	parser.ParseInlineNodes(mainInlineParser)

	// TableHeadRow > TableHeadCell > Text
	assert.Equal(t, "foo", node.FirstChild.FirstChild.FirstChild.Text)
	assert.Equal(t, "123", node.FirstChild.FirstChild.Next.FirstChild.Text)
	assert.Equal(t, "bar", node.FirstChild.LastChild.FirstChild.Text)

	// TableBodyRow > TableBodyCell > Text
	assert.Equal(t, "cell11", node.FirstChild.Next.FirstChild.FirstChild.Text)
	assert.Equal(t, "cell12", node.FirstChild.Next.FirstChild.Next.FirstChild.Text)
	assert.Equal(t, "cell13", node.FirstChild.Next.LastChild.FirstChild.Text)

	// TableBodyRow > TableBodyCell > Text
	assert.Equal(t, "cell21", node.FirstChild.Next.Next.FirstChild.FirstChild.Text)
	assert.Equal(t, "cell22", node.FirstChild.Next.Next.FirstChild.Next.FirstChild.Text)
	assert.Nil(t, node.FirstChild.Next.Next.LastChild.FirstChild)

	// TableBodyRow > TableBodyCell > Text
	assert.Equal(t, "cell31", node.FirstChild.Next.Next.Next.FirstChild.FirstChild.Text)
	assert.Nil(t, node.FirstChild.Next.Next.Next.FirstChild.Next.FirstChild)
	assert.Nil(t, node.FirstChild.Next.Next.Next.LastChild.FirstChild)

	// TableBodyRow > TableBodyCell > Text
	assert.Equal(t, "cell41", node.LastChild.FirstChild.FirstChild.Text)
	assert.Equal(t, "cell42", node.LastChild.FirstChild.Next.FirstChild.Text)
	assert.Equal(t, "cell43", node.LastChild.LastChild.FirstChild.Text)
}

func Test_parseTableCells(t *testing.T) {
	cases := []struct {
		line  string
		cells []string
	}{
		{"|foo|bar|", []string{"foo", "bar"}},
		{"foo|bar|", []string{"foo", "bar"}},
		{"|foo|bar", []string{"foo", "bar"}},
		{"foo|bar", []string{"foo", "bar"}},
		{"  \t  | \t foo | bar \t |  \t  ", []string{"foo", "bar"}},
		{` \|foo\| | \|bar\| `, []string{`|foo|`, `|bar|`}},
		{"| |", []string{""}},
		{"", []string{""}},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.line)
		cells := parseTableCells(c.line)

		assert.Equal(t, c.cells, cells, message)
	}
}

func Test_trimTableLine(t *testing.T) {
	cases := []struct {
		line              string
		result            string
		hasEscapedEndPipe bool
	}{
		{"|foo|bar|", "foo|bar", false},
		{"foo|bar|", "foo|bar", false},
		{"|foo|bar", "foo|bar", false},
		{"foo|bar", "foo|bar", false},
		{"   | foo | bar |   ", "foo | bar", false},
		{"  \t foo | bar |   ", "foo | bar", false},
		{`|foo|bar\|`, `foo|bar\|`, true},
		{`  |foo|bar\|  `, `foo|bar\|`, true},
		{`  | foo | bar \|  `, `foo | bar \|`, true},
		{"|b", "b", false},
		{"  |  ", "", false},
		{"  ||  ", "", false},
		{"  | |  ", "", false},
		{"     ", "", false},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.line)
		result, hasEscapedEndPipe := trimTableLine(c.line)

		assert.Equal(t, c.result, result, message)
		assert.Equal(t, c.hasEscapedEndPipe, hasEscapedEndPipe, message)
	}
}
