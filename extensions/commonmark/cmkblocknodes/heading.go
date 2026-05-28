package cmkblocknodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

type HeadingData struct {
	Level int
}

func NewHeadingNode(mark rune, level int) *ast.Node {
	node := ast.NewBlockNode(mark, Heading)
	node.Data = &HeadingData{Level: level}

	return node
}
