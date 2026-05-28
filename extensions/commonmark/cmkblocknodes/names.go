package cmkblocknodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

const (
	ThematicBreak ast.NodeCode = 2101
	Heading       ast.NodeCode = 2102
	FencedCode    ast.NodeCode = 2103
	HTML          ast.NodeCode = 2104
	BlockQuote    ast.NodeCode = 2105
	List          ast.NodeCode = 2106
	ListItem      ast.NodeCode = 2107
)

func Names() map[ast.NodeCode]string {
	return map[ast.NodeCode]string{
		ThematicBreak: "ThematicBreak",
		Heading:       "Heading",
		FencedCode:    "FencedCode",
		HTML:          "HTML",
		BlockQuote:    "BlockQuote",
		List:          "List",
		ListItem:      "ListItem",
	}
}
