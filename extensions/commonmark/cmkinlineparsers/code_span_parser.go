package cmkinlineparsers

import (
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type CodeSpanParser struct {
}

func NewCodeSpanParser() *CodeSpanParser {
	return &CodeSpanParser{}
}

func (p *CodeSpanParser) Parse(cursor *common.Cursor, ctx *inlineparsers.Context) *ast.Node {
	openCount := 1
	closeCount := 0
	spaceOnly := true
	hasInnerMark := false
	text := cursor.Tail()
	startIndex := 1
	endIndex := 1

	for i, c := range text[1:] {
		endIndex = startIndex + i
		if c == '`' {
			openCount++
		} else {
			break
		}
	}

	if endIndex+1 == len(text) {
		cursor.Advance(openCount - 1)
		return inlinenodes.NewTextNode(strings.Repeat("`", openCount))
	}

	startIndex = endIndex
	s := text[startIndex:]
	runeCount := 0

	for i, c := range s {
		endIndex = startIndex + i
		runeCount++

		if c == '`' {
			closeCount++
			hasInnerMark = true
		} else {
			if (c != ' ' && c != '\n') || (hasInnerMark && closeCount != openCount) {
				spaceOnly = false
			}
			if closeCount == openCount {
				cursor.Advance(runeCount - 1 + openCount - 1)
				return p.newCodeSpanNode(text[startIndex:endIndex-closeCount], spaceOnly)
			}
			closeCount = 0
		}
	}

	if closeCount == openCount {
		cursor.AdvanceToEnd()
		return p.newCodeSpanNode(text[startIndex:len(text)-closeCount], spaceOnly)
	}

	cursor.Advance(openCount - 1)
	return inlinenodes.NewTextNode(strings.Repeat("`", openCount))
}

func (p *CodeSpanParser) newCodeSpanNode(text string, spaceOnly bool) *ast.Node {
	text = strings.ReplaceAll(text, "\n", " ")

	if !spaceOnly && len(text) >= 3 && text[0] == ' ' && text[len(text)-1] == ' ' {
		return cmkinlinenodes.NewCodeSpanNode(text[1 : len(text)-1])
	}

	return cmkinlinenodes.NewCodeSpanNode(text)
}
