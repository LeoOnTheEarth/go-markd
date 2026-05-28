package cmkinlineparsers

import (
	"fmt"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/settings"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"

	"github.com/stretchr/testify/assert"
)

func Test_RawHtmlParser_Parse(t *testing.T) {
	var parser *RawHtmlParser
	cases := []struct {
		content     string
		useSetting  bool
		isNil       bool
		text        string
		nodeCode    ast.NodeCode
		cursorIndex int
	}{
		{"<!--> foo", false, false, "<!-->", cmkinlinenodes.RawHTML, 4},
		{"<!---> foo", false, false, "<!--->", cmkinlinenodes.RawHTML, 5},
		{"<!-- foo --> bar", false, false, "<!-- foo -->", cmkinlinenodes.RawHTML, 11},
		{"<!-- \nfoo\n --> bar", false, false, "<!-- \nfoo\n -->", cmkinlinenodes.RawHTML, 13},
		{"<? foo ?> bar", false, false, "<? foo ?>", cmkinlinenodes.RawHTML, 8},
		{"<? \nfoo\n ?> bar", false, false, "<? \nfoo\n ?>", cmkinlinenodes.RawHTML, 10},
		{"<![CDATA[ foo ]]> bar", false, false, "<![CDATA[ foo ]]>", cmkinlinenodes.RawHTML, 16},
		{"<![CDATA[ \nfoo\n ]]> bar", false, false, "<![CDATA[ \nfoo\n ]]>", cmkinlinenodes.RawHTML, 18},
		{"<! foo > bar", false, false, "<! foo >", cmkinlinenodes.RawHTML, 7},
		{"<! \nfoo\n > bar", false, false, "<! \nfoo\n >", cmkinlinenodes.RawHTML, 9},
		{"<div>foo</div>", false, false, "<div>", cmkinlinenodes.RawHTML, 4},
		{`<img src="/url" /> bar`, false, false, "<img src=\"/url\" />", cmkinlinenodes.RawHTML, 17},
		{"</div>foo", false, false, "</div>", cmkinlinenodes.RawHTML, 5},

		// invalid start pattern
		{"<@ foo > bar", false, true, "", cmkinlinenodes.RawHTML, 0},
		{"<$ foo > bar", false, true, "", cmkinlinenodes.RawHTML, 0},

		// invalid end pattern
		{"<!-- foo -> bar", false, true, "", cmkinlinenodes.RawHTML, 0},
		{"<!-- \nfoo\n -> bar", false, true, "", cmkinlinenodes.RawHTML, 0},
		{"<? foo > bar", false, true, "", cmkinlinenodes.RawHTML, 0},
		{"<? \nfoo\n > bar", false, true, "", cmkinlinenodes.RawHTML, 0},
		{"<![CDATA[ foo ]> bar", false, true, "", cmkinlinenodes.RawHTML, 0},
		{"<![CDATA[ \nfoo\n ]> bar", false, true, "", cmkinlinenodes.RawHTML, 0},
		{"<! foo bar", false, true, "", cmkinlinenodes.RawHTML, 0},
		{"<! \nfoo\n bar", false, true, "", cmkinlinenodes.RawHTML, 0},

		// with tag filter
		{`<textarea foo="bar">`, true, false, `<textarea foo="bar">`, inlinenodes.Text, 19},
		{`<TEXTarea foo="bar">`, true, false, `<TEXTarea foo="bar">`, inlinenodes.Text, 19},
		{`<script type="javascript">`, true, false, `<script type="javascript">`, inlinenodes.Text, 25},
		{`<ScripT type="javascript">`, true, false, `<ScripT type="javascript">`, inlinenodes.Text, 25},
		{`<style type="css">`, true, false, `<style type="css">`, inlinenodes.Text, 17},
		{`<sTYle type="css">`, true, false, `<sTYle type="css">`, inlinenodes.Text, 17},
		{`<div foo="bar">`, true, false, `<div foo="bar">`, cmkinlinenodes.RawHTML, 14},
	}

	setting := settings.NewHtmlTagFilterSetting()
	setting.Add("textarea")
	setting.Add("SCRIPT")
	setting.Add("STYLE")

	for index, c := range cases {
		if c.useSetting {
			parser = NewRawHtmlParser(setting)
		} else {
			parser = NewRawHtmlParser(settings.NewHtmlTagFilterSetting())
		}

		message := fmt.Sprintf("case[%d] %q", index, c.content)
		cursor := common.NewCursor(c.content)
		ctx := inlineparsers.NewContext(nil, common.NewLinkReferenceDefinitionMap())
		node := parser.Parse(cursor, ctx)

		if c.isNil {
			assert.Nil(t, node, message)
		} else if node == nil {
			assert.NotNil(t, node, message)
		} else {
			assert.Equal(t, c.nodeCode, node.Code, message)
			assert.Equal(t, c.text, node.Text, message)
			assert.Equal(t, c.cursorIndex, cursor.Index(), message)
		}
	}
}
