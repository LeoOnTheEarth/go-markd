package blockparsers

import (
	"github.com/LeoOnTheEarth/go-markd/common"
)

type StartParser interface {
	// Start analyzes current line and returns related ContinueParsers or returns nil when there is no valid node.
	Start(cursor *common.LineCursor, ctx *Context) []ContinueParser

	// BeforeAddNode is called before adding a new child node. We can modify the node tree in this method.
	// For example: before adding an SetextHeading Node, need to remove the latest paragraph node,
	// and set the paragraph content to SetextHeading Node's content. (see SetextHeadingContinueParser in commonmark
	// extension)
	BeforeAddNode(continueParser ContinueParser, ctx *Context)
}
