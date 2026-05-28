package cmkinlineparsers

import (
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/helpers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type AutoLinkParser struct {
}

func NewAutoLinkParser() *AutoLinkParser {
	return &AutoLinkParser{}
}

func (p *AutoLinkParser) Parse(cursor *common.Cursor, ctx *inlineparsers.Context) *ast.Node {
	cursor.Advance(1)

	text := cursor.Tail()

	if index := strings.IndexRune(text, '>'); index == -1 {
		return nil
	} else {
		text = text[:index]
	}

	if index := strings.IndexRune(text, ':'); 2 <= index && index <= 32 && helpers.IsLetterByte(text[0]) {
		count := 0

		for _, c := range text[:index] {
			if !helpers.IsLetterOrDigit(c) && c != '+' && c != '.' && c != '-' {
				return nil
			}
			count++
		}

		for _, c := range text[index+1:] {
			if helpers.IsControl(c) || c == ' ' || c == '<' {
				return nil
			}
			count++
		}

		cursor.Advance(count + 1)

		return p.newLinkNode(text, text)
	} else if index = strings.IndexRune(text, '@'); index != -1 && p.isEmail(text, index) {
		cursor.AdvanceTo(cursor.Index() + len(text))

		return p.newLinkNode(text, "mailto:"+text)
	}

	return nil
}

// index is the position of '@'
func (p *AutoLinkParser) isEmail(text string, index int) bool {
	for _, c := range text[:index] {
		if !helpers.IsLetterOrDigit(c) && !strings.ContainsRune(".!#$%&'*+/=?^_`{|}~-", c) {
			return false
		}
	}

	domainPartCount := 0

	for {
		if index+1 == len(text) {
			break
		}
		index++

		if text[index] == '.' {
			index++
		}

		if !helpers.IsLetterOrDigitByte(text[index]) {
			return false
		}
		index++

		count := 0

		for i, c := range text[index:] {
			if !helpers.IsLetterOrDigit(c) && c != '-' {
				if c != '.' || index+i+1 == len(text) {
					return false
				}
				break
			}
			count++
		}

		if count > 62 || (count > 0 && !helpers.IsLetterOrDigitByte(text[index+count-1])) {
			return false
		}

		index = index + count - 1
		domainPartCount++
	}

	return domainPartCount > 0
}

func (p *AutoLinkParser) newLinkNode(text, destination string) *ast.Node {
	n := cmkinlinenodes.NewLinkNode(destination, "")
	n.AddChild(inlinenodes.NewTextNode(text))

	return n
}
