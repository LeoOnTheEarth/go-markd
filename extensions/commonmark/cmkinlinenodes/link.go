package cmkinlinenodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

type LinkData struct {
	Destination string
	Title       string
}

func NewLinkNode(destination, title string) *ast.Node {
	n := ast.NewInlineNode('[', Link, "")
	n.Data = &LinkData{
		Destination: destination,
		Title:       title,
	}

	return n
}
