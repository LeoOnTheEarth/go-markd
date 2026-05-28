package cmkinlinenodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

type ImageData struct {
	Destination string
	Title       string
}

func NewImageNode(destination, title string) *ast.Node {
	n := ast.NewInlineNode('!', Image, "")
	n.Data = &ImageData{
		Destination: destination,
		Title:       title,
	}

	return n
}
