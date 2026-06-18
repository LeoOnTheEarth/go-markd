package cmkinlineparsers

import (
	"strings"
	"unicode"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkdelimiters"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type EmphasisParser struct {
}

func NewEmphasisParser() *EmphasisParser {
	return &EmphasisParser{}
}

func (p *EmphasisParser) Parse(cursor *common.Cursor, ctx *inlineparsers.Context) *ast.Node {
	node, delimiter := ParseEmphasis(cursor)

	if delimiter != nil && (delimiter.CanOpen || delimiter.CanClose) {
		ctx.DelimiterStack().Push(delimiter)
	}

	return node
}

func ParseEmphasis(cursor *common.Cursor) (node *ast.Node, delimiter *ast.Delimiter) {
	mark := cursor.Current()
	markIndex := cursor.Index()
	markCount := 0
	previousChar := '\n'
	nextChar := '\n'
	isLeftFlanking := false
	isRightFlanking := false
	canOpen := false
	canClose := false

	if c := cursor.Previous(); c != rune(0) {
		previousChar = c
	}

	for _, c := range cursor.Tail() {
		if mark == c {
			markCount++
		} else {
			break
		}
	}

	cursor.Advance(markCount - 1)

	if c := cursor.Peek(1); c != rune(0) {
		nextChar = c
	}

	followedByWhitespace := unicode.IsSpace(nextChar)
	followedByPunctuation := unicode.IsPunct(nextChar) || unicode.IsSymbol(nextChar)
	precededByWhitespace := unicode.IsSpace(previousChar)
	precededByPunctuation := unicode.IsPunct(previousChar) || unicode.IsSymbol(previousChar)

	if !followedByWhitespace && (!followedByPunctuation || precededByWhitespace || precededByPunctuation) {
		isLeftFlanking = true
	}
	if !precededByWhitespace && (!precededByPunctuation || followedByWhitespace || followedByPunctuation) {
		isRightFlanking = true
	}

	if '*' == mark {
		canOpen = isLeftFlanking
		canClose = isRightFlanking
	} else {
		if isLeftFlanking && (!isRightFlanking || precededByPunctuation) {
			canOpen = true
		}
		if isRightFlanking && (!isLeftFlanking || followedByPunctuation) {
			canClose = true
		}
	}

	node = inlinenodes.NewTextNode(strings.Repeat(string(mark), markCount))
	node.Mark = mark

	if canOpen || canClose {
		delimiter = ast.NewDelimiter(
			cmkdelimiters.Emphasis,
			mark,
			markCount,
			canOpen,
			canClose,
			isLeftFlanking,
			isRightFlanking,
			previousChar,
			nextChar,
			markIndex,
			node,
		)
	}

	return node, delimiter
}
