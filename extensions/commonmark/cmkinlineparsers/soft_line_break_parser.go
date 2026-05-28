package cmkinlineparsers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type SoftLineBreakParser struct {
}

func NewSoftLineBreakParser() *SoftLineBreakParser {
	return &SoftLineBreakParser{}
}

func (p *SoftLineBreakParser) Parse(cursor *common.Cursor, ctx *inlineparsers.Context) *ast.Node {
	return cmkinlinenodes.NewSoftLineBreakNode()
}
