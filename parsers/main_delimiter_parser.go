package parsers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/parsers/delimiterparsers"
)

type MainDelimiterParser struct {
	delimiterParsers map[rune]delimiterparsers.DelimiterParser
}

func NewMainDelimiterParser() *MainDelimiterParser {
	return &MainDelimiterParser{
		delimiterParsers: map[rune]delimiterparsers.DelimiterParser{},
	}
}

// Parse parses with a start delimiter in the delimiter stack (parses from bottom to top).
func (p *MainDelimiterParser) Parse(delimiter *ast.Delimiter, stack *ast.DelimiterStack) {
	openerStack := ast.NewDelimiterStack()

	for delimiter != nil {
		next := delimiter.Top
		stack.Detach(delimiter)

		if delimiter.CanClose {
			opener := openerStack.Find(delimiter.Mark, nil)

			for opener != nil {
				// [Ref] 6.2 Emphasis and strong emphasis: Rule 9 and Rule 10
				if (!opener.CanOpenAndClose && !delimiter.CanOpenAndClose) ||
					(opener.OriginalLength+delimiter.OriginalLength)%3 != 0 ||
					(opener.OriginalLength%3 == 0 && delimiter.OriginalLength%3 == 0) {
					p.parseInlineNode(opener, delimiter)

					if opener.Length == 0 {
						nextOpener := openerStack.Find(delimiter.Mark, opener)
						openerStack.DetachUntil(opener)
						opener = nextOpener
					}
					if delimiter.Length == 0 {
						break
					}
				} else {
					opener = openerStack.Find(delimiter.Mark, opener)
				}
			}
		}

		if delimiter.CanOpen && delimiter.Length > 0 {
			openerStack.Push(delimiter)
		}

		delimiter = next
	}
}

func (p *MainDelimiterParser) parseInlineNode(opener *ast.Delimiter, closer *ast.Delimiter) {
	if parser := p.findDelimiterParser(opener.Mark); parser != nil {
		if newNode := parser.Parse(opener, closer); newNode != nil {
			for _, node := range opener.InlineNode.NextSiblings() {
				if node == closer.InlineNode {
					break
				}
				newNode.AddChild(node)
			}

			if opener.Length == 0 {
				opener.InlineNode.ReplaceWith(newNode)
			} else {
				opener.InlineNode.AddNext(newNode)
			}

			if closer.Length == 0 {
				closer.InlineNode.Detach()
			}

			if opener.Length > 0 && closer.Length > 0 {
				p.parseInlineNode(opener, closer)
			}
		}
	}
}

func (p *MainDelimiterParser) findDelimiterParser(mark rune) delimiterparsers.DelimiterParser {
	if _, exist := p.delimiterParsers[mark]; exist == true {
		return p.delimiterParsers[mark]
	}

	return nil
}

func (p *MainDelimiterParser) Add(marks string, parser delimiterparsers.DelimiterParser) {
	if parser != nil {
		for _, mark := range marks {
			p.delimiterParsers[mark] = parser
		}
	}
}
