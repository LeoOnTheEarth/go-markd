package cmkinlineparsers

import (
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/helpers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type HtmlEntityParser struct {
}

func NewHtmlEntityParser() *HtmlEntityParser {
	return &HtmlEntityParser{}
}

func (p *HtmlEntityParser) Parse(cursor *common.Cursor, ctx *inlineparsers.Context) *ast.Node {
	sb := strings.Builder{}

	for _, c := range cursor.Tail() {
		if helpers.IsSpace(c) {
			break
		}

		sb.WriteRune(c)

		if c == ';' {
			escaped := sb.String()
			unescaped := helpers.UnescapeHtmlEntity(escaped)

			if unescaped == escaped {
				return nil
			}

			cursor.Advance(len(escaped) - 1)

			return inlinenodes.NewTextNode(unescaped)
		}
	}

	return nil
}
