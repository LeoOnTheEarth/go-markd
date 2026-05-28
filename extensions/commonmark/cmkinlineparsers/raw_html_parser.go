package cmkinlineparsers

import (
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/settings"
	"github.com/LeoOnTheEarth/go-markd/helpers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type RawHtmlParser struct {
	tagFilterSetting *settings.HtmlTagFilterSetting
}

func NewRawHtmlParser(tagFilterSetting *settings.HtmlTagFilterSetting) *RawHtmlParser {
	return &RawHtmlParser{
		tagFilterSetting: tagFilterSetting,
	}
}

func (p *RawHtmlParser) Parse(cursor *common.Cursor, ctx *inlineparsers.Context) *ast.Node {
	text := cursor.Tail()

	for _, pattern := range []string{"<!-->", "<!--->"} {
		if len(text) >= len(pattern) && text[:len(pattern)] == pattern {
			cursor.Advance(len(pattern) - 1)
			return cmkinlinenodes.NewRawHtmlNode(pattern)
		}
	}

	pairs := []string{
		"<!--", "-->",
		"<?", "?>",
		"<![CDATA[", "]]>",
		"<!", ">",
	}
	for i := 0; i < len(pairs); i += 2 {
		if len(text) >= len(pairs[i]) && text[:len(pairs[i])] == pairs[i] {
			if index := strings.Index(text, pairs[i+1]); index != -1 {
				node := cmkinlinenodes.NewRawHtmlNode(text[:index+len(pairs[i+1])])
				cursor.Advance(index + len(pairs[i+1]) - 1)
				return node
			}
			return nil
		}
	}

	if ok, isClosingTag, isComplete, tagName, endIndex := helpers.ParseHtmlTagName(text); ok {
		filtered := p.tagFilterSetting.IsFiltered(tagName)

		if ok, endIndex = helpers.ValidateHtmlOpenAndClosingTag(text, endIndex, isClosingTag, isComplete); ok {
			cursor.Advance(endIndex - 1)

			if filtered {
				return inlinenodes.NewTextNode(text[:endIndex])
			}
			return cmkinlinenodes.NewRawHtmlNode(text[:endIndex])
		}
	}

	return nil
}
