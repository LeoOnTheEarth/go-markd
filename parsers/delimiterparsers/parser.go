package delimiterparsers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

type DelimiterParser interface {
	Parse(opener *ast.Delimiter, closer *ast.Delimiter) *ast.Node
}
