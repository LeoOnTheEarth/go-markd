package gfminlineparsers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlineparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type StrikethroughParser struct {
}

func NewStrikethroughParser() *StrikethroughParser {
	return &StrikethroughParser{}
}

func (p *StrikethroughParser) Parse(cursor *common.Cursor, ctx *inlineparsers.Context) *ast.Node {
	node, delimiter := cmkinlineparsers.ParseEmphasis(cursor)

	if delimiter != nil && (delimiter.CanOpen || delimiter.CanClose) && delimiter.Length <= 2 {
		ctx.DelimiterStack().Push(delimiter)
	}

	return node
}
