package cmkinlinenodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

func NewRawHtmlNode(text string) *ast.Node {
	return ast.NewInlineNode('<', RawHTML, text)
}
