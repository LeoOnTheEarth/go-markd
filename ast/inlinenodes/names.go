package inlinenodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

const (
	Text ast.NodeCode = 1201
)

var names = map[ast.NodeCode]string{
	Text: "Text",
}

func Names() map[ast.NodeCode]string {
	return names
}
