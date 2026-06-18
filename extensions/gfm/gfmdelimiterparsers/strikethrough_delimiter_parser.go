package gfmdelimiterparsers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/extensions/gfm/gfminlinenodes"
)

type StrikethroughDelimiterParser struct {
}

func NewStrikethroughDelimiterParser() *StrikethroughDelimiterParser {
	return &StrikethroughDelimiterParser{}
}

func (p *StrikethroughDelimiterParser) Parse(opener *ast.Delimiter, closer *ast.Delimiter) (newNode *ast.Node) {
	if opener.Length != closer.Length || opener.Length <= 0 || opener.Length > 2 {
		return nil
	}

	opener.Length = 0
	closer.Length = 0
	opener.InlineNode.Text = ""
	closer.InlineNode.Text = ""

	return gfminlinenodes.NewStrikethroughNode()
}
