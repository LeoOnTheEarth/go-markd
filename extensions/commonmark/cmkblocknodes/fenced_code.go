package cmkblocknodes

import (
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/helpers"
)

type FencedCodeData struct {
	Language string
	Info     string
}

func NewFencedCodeNode(mark rune, info string) *ast.Node {
	n := ast.NewBlockNode(mark, FencedCode)
	parts := strings.SplitN(info, " ", 2)
	language := strings.Builder{}

	for i, c := range parts[0] {
		if c == '\\' && i+1 < len(parts[0]) && helpers.IsPunctuationByte(parts[0][i+1]) {
			continue
		}
		language.WriteRune(c)
	}

	if len(parts) == 2 {
		n.Data = &FencedCodeData{Language: helpers.UnescapeHtmlEntity(language.String()), Info: parts[1]}
	} else {
		n.Data = &FencedCodeData{Language: helpers.UnescapeHtmlEntity(language.String()), Info: ""}
	}

	return n
}
