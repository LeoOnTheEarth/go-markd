package cmkdelimiterparsers

import (
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
)

type EmphasisDelimiterParser struct {
}

func NewEmphasisDelimiterParser() *EmphasisDelimiterParser {
	return &EmphasisDelimiterParser{}
}

func (p *EmphasisDelimiterParser) Parse(opener *ast.Delimiter, closer *ast.Delimiter) (newNode *ast.Node) {
	if opener.Length >= 2 && closer.Length >= 2 {
		opener.DecreaseLength(2)
		closer.DecreaseLength(2)
		newNode = cmkinlinenodes.NewStrongNode(opener.InlineNode.Mark)
	} else if opener.Length >= 1 && closer.Length >= 1 {
		opener.DecreaseLength(1)
		closer.DecreaseLength(1)
		newNode = cmkinlinenodes.NewEmphasisNode(opener.InlineNode.Mark)
	}

	if newNode != nil {
		if opener.Length > 0 {
			opener.InlineNode.Text = strings.Repeat(string(opener.Mark), opener.Length)
		} else {
			opener.InlineNode.Text = ""
		}

		if closer.Length > 0 {
			closer.InlineNode.Text = strings.Repeat(string(closer.Mark), closer.Length)
		} else {
			closer.InlineNode.Text = ""
		}
	}

	return newNode
}
