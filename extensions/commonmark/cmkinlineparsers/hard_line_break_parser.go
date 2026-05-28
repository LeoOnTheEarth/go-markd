package cmkinlineparsers

import (
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type HardLineBreakParser struct {
}

func NewHardLineBreakParser() *HardLineBreakParser {
	return &HardLineBreakParser{}
}

func (p *HardLineBreakParser) Parse(cursor *common.Cursor, ctx *inlineparsers.Context) *ast.Node {
	spaceCount := 0
	removeTailSpaces := true

	for _, char := range cursor.Tail() {
		if char == '\n' {
			cursor.Advance(spaceCount)

			if cursor.Peek(1) != 0 {
				if spaceCount == 1 {
					return cmkinlinenodes.NewSoftLineBreakNode()
				}
				return cmkinlinenodes.NewHardLineBreakNode()
			}

			return inlinenodes.NewTextNode("")
		} else if char != ' ' {
			removeTailSpaces = false
			break
		}
		spaceCount++
	}

	if spaceCount > 1 {
		cursor.Advance(spaceCount - 1)

		if removeTailSpaces {
			return inlinenodes.NewTextNode("")
		}
		return inlinenodes.NewTextNode(strings.Repeat(" ", spaceCount))
	}

	return nil
}
