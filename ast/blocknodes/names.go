package blocknodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

const (
	Document     ast.NodeCode = 1101
	Paragraph    ast.NodeCode = 1102
	IndentedCode ast.NodeCode = 1103
)

var names = map[ast.NodeCode]string{
	Document:     "Document",
	Paragraph:    "Paragraph",
	IndentedCode: "IndentedCode",
}

func Names() map[ast.NodeCode]string {
	return names
}
