package blockparsers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type ContinueType uint8

const (
	Continue    ContinueType = 1
	Discontinue ContinueType = 2
	Close       ContinueType = 3
)

type ContinueParser interface {
	Node() *ast.Node
	IsContainer() bool
	CanAddLazyContinuationLine() bool
	ShouldParseInlineNodes() bool

	Continue(cursor *common.LineCursor, ctx *Context) ContinueType
	AddLine(line string)

	CanAddNode(node *ast.Node) bool
	Close(ctx *Context)

	ParseInlineNodes(mainInlineParser inlineparsers.MainInlineParserInterface)
}
