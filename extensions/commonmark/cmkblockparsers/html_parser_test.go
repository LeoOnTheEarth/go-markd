package cmkblockparsers

import (
	"fmt"
	"strings"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/settings"
	"github.com/LeoOnTheEarth/go-markd/parsers/blockparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"

	"github.com/stretchr/testify/assert"
)

func Test_HtmlStartParser_Start(t *testing.T) {
	cases := []struct {
		text          string
		isNil         bool
		htmlBlockType htmlBlockType
	}{
		{`<pre    `, false, htmlBlockType1},
		{`<script    `, false, htmlBlockType1},
		{`<pre bar>`, false, htmlBlockType1},
		{`<script bar>`, false, htmlBlockType1},
		{`<!--`, false, htmlBlockType2},
		{`<!--    `, false, htmlBlockType2},
		{`<!------`, false, htmlBlockType2},
		{`<!-- foobar`, false, htmlBlockType2},
		{`<?`, false, htmlBlockType3},
		{`<?    `, false, htmlBlockType3},
		{`<? foobar`, false, htmlBlockType3},
		{`<!f`, false, htmlBlockType4},
		{`<!F`, false, htmlBlockType4},
		{`<!foobar`, false, htmlBlockType4},
		{`<!FOOBAR`, false, htmlBlockType4},
		{`<![CDATA[`, false, htmlBlockType5},
		{`<![CDATA[   `, false, htmlBlockType5},
		{`<![CDATA[[[[`, false, htmlBlockType5},
		{`<address>`, false, htmlBlockType6},
		{`<address   >`, false, htmlBlockType6},
		{`<address/>`, false, htmlBlockType6},
		{`<address   />`, false, htmlBlockType6},
		{`<address    > foobar`, false, htmlBlockType6},
		{`<address   /> foobar`, false, htmlBlockType6},
		{`<section      foobar`, false, htmlBlockType6},
		{`<foo bar>`, false, htmlBlockType7},
		{`<foo bar=123>`, false, htmlBlockType7},
		{`<foo bar='123'>`, false, htmlBlockType7},
		{`<foo bar="123">`, false, htmlBlockType7},
		{`</foo>`, false, htmlBlockType7},
		{`</foo/>`, false, htmlBlockType7},
		{`</foo  >`, false, htmlBlockType7},
		{`</foo />`, false, htmlBlockType7},
		{`<foo  `, true, htmlBlockType7},
		{`</foo  `, true, htmlBlockType7},
		{`</foo bar `, true, htmlBlockType7},
		{`<foo> bar `, true, htmlBlockType7},
		{`<invalid=tag-name `, true, htmlBlockType1},
	}
	parser := NewHtmlStartParser(settings.NewHtmlTagFilterSetting())

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.text)
		ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))
		cursor := ctx.SetCursor(c.text, 1)
		result := parser.Start(cursor, ctx)

		if c.isNil {
			assert.Nil(t, result, message)
		} else if result == nil {
			assert.NotNil(t, result, message)
		} else {
			assert.Equal(t, 1, len(result), message)

			continueParser := result[0].(*HtmlContinueParser)

			assert.Equal(t, c.htmlBlockType, continueParser.htmlBlockType, message)
			assert.Equal(t, 0, len(continueParser.lines), message)
			assert.True(t, continueParser.continuable, message)

			parser.BeforeAddNode(continueParser, ctx) // for coverage
		}
	}
}

func Test_HtmlStartParser_Start_Type7(t *testing.T) {
	continueParserList := blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser())
	ctx := blockparsers.NewContext(continueParserList)
	cursor := ctx.SetCursor("<type7tag foo='bar'>", 1)
	paragraphContinueParser := blockparsers.NewParagraphContinueParser()
	startParser := NewHtmlStartParser(settings.NewHtmlTagFilterSetting())

	paragraphContinueParser.AddLine("paragraph")
	continueParserList.Add(blockparsers.NewParagraphContinueParser(), ctx)

	continueParsers := startParser.Start(cursor, ctx)

	assert.Nil(t, continueParsers)
}

func Test_NewHtmlContinueParser(t *testing.T) {
	for _, htmlType := range []htmlBlockType{htmlBlockType1, htmlBlockType2, htmlBlockType3, htmlBlockType4, htmlBlockType5, htmlBlockType6, htmlBlockType7} {
		parser := NewHtmlContinueParser(htmlType, false)

		assert.Equal(t, cmkblocknodes.HTML, parser.Node().Code)
		assert.Equal(t, htmlType, parser.htmlBlockType)
		assert.Equal(t, 0, len(parser.lines))
		assert.True(t, parser.continuable)
		assert.False(t, parser.IsContainer())
		assert.False(t, parser.CanAddLazyContinuationLine())
		assert.False(t, parser.ShouldParseInlineNodes())
		assert.False(t, parser.CanAddNode(nil))

		parser.ParseInlineNodes(&inlineparsers.TestMainInlineParser{}) // for coverage
	}

	for _, htmlType := range []htmlBlockType{htmlBlockType1, htmlBlockType2, htmlBlockType3, htmlBlockType4, htmlBlockType5, htmlBlockType6, htmlBlockType7} {
		parser := NewHtmlContinueParser(htmlType, true)

		assert.Equal(t, inlinenodes.Text, parser.Node().Code)
	}
}

func Test_HtmlContinueParser_Continue(t *testing.T) {
	for _, htmlType := range []htmlBlockType{htmlBlockType1, htmlBlockType2, htmlBlockType3, htmlBlockType4, htmlBlockType5} {
		cases := map[bool]blockparsers.ContinueType{
			true:  blockparsers.Continue,
			false: blockparsers.Discontinue,
		}
		for continuable, continueType := range cases {
			parser := NewHtmlContinueParser(htmlType, false)
			parser.continuable = continuable
			ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))
			cursor := ctx.SetCursor("", 2)

			assert.Equal(t, continueType, parser.Continue(cursor, ctx))
		}
	}

	for _, htmlType := range []htmlBlockType{htmlBlockType6, htmlBlockType7} {
		cases := map[string]blockparsers.ContinueType{
			"foobar": blockparsers.Continue,
			"":       blockparsers.Discontinue,
			"   ":    blockparsers.Discontinue,
			" \t ":   blockparsers.Discontinue,
		}
		for content, continueType := range cases {
			parser := NewHtmlContinueParser(htmlType, false)
			ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))
			cursor := ctx.SetCursor(content, 2)

			assert.Equal(t, continueType, parser.Continue(cursor, ctx))
		}
	}
}

func Test_HtmlContinueParser_AddLine(t *testing.T) {
	cases := []struct {
		htmlType    htmlBlockType
		firstLine   string
		line        string
		lines       []string
		continuable bool
	}{
		{htmlBlockType1, "<pre>", "foobar", []string{"<pre>", "foobar"}, true},
		{htmlBlockType1, "<pre>", "</pre>", []string{"<pre>", "</pre>"}, false},
		{htmlBlockType1, "<pre>", "</script> foobar", []string{"<pre>", "</script> foobar"}, false},
		{htmlBlockType2, "<!--", "foobar", []string{"<!--", "foobar"}, true},
		{htmlBlockType2, "<!--", "-->", []string{"<!--", "-->"}, false},
		{htmlBlockType2, "<!--", "---->", []string{"<!--", "---->"}, false},
		{htmlBlockType3, "<?", "foobar", []string{"<?", "foobar"}, true},
		{htmlBlockType3, "<?", "?>", []string{"<?", "?>"}, false},
		{htmlBlockType3, "<?", "?> foobar", []string{"<?", "?> foobar"}, false},
		{htmlBlockType4, "<!", "foobar", []string{"<!", "foobar"}, true},
		{htmlBlockType4, "<!", ">", []string{"<!", ">"}, false},
		{htmlBlockType4, "<!", "> foobar", []string{"<!", "> foobar"}, false},
		{htmlBlockType5, "<![CDATA[", "foobar", []string{"<![CDATA[", "foobar"}, true},
		{htmlBlockType5, "<![CDATA[", "]]>", []string{"<![CDATA[", "]]>"}, false},
		{htmlBlockType5, "<![CDATA[", "]]> foobar", []string{"<![CDATA[", "]]> foobar"}, false},
		{htmlBlockType6, "<div>", "foobar", []string{"<div>", "foobar"}, true},
		{htmlBlockType6, "<div>", "</div>", []string{"<div>", "</div>"}, true},
		{htmlBlockType6, "<div>", "</div> foobar", []string{"<div>", "</div> foobar"}, true},
		{htmlBlockType7, "<foo>", "foobar", []string{"<foo>", "foobar"}, true},
		{htmlBlockType7, "<foo>", "</foo>", []string{"<foo>", "</foo>"}, true},
		{htmlBlockType7, "<foo>", "</foo> foobar", []string{"<foo>", "</foo> foobar"}, true},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] htmlBlockType%d [%q]", index, c.htmlType, strings.Join(c.lines, "\n"))
		parser := NewHtmlContinueParser(c.htmlType, false)

		parser.AddLine(c.firstLine)
		parser.AddLine(c.line)

		assert.Equal(t, c.lines, parser.lines, message)
		assert.Equal(t, c.continuable, parser.continuable, message)
	}
}

func Test_HtmlContinueParser_Close(t *testing.T) {
	cases := []struct {
		lines []string
		text  string
	}{
		{[]string{"<div>", "  Hello World", "      </div>"}, "<div>\n  Hello World\n      </div>"},
		{[]string{"<div>", "  Hello World", "      </div>", ""}, "<div>\n  Hello World\n      </div>"},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, strings.Join(c.lines, "\n"))
		parser := NewHtmlContinueParser(htmlBlockType6, false)
		ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(blockparsers.NewDocumentContinueParser()))

		for _, line := range c.lines {
			parser.AddLine(line)
		}

		parser.Close(ctx)

		assert.Equal(t, c.text, parser.Node().Text, message)
	}
}
