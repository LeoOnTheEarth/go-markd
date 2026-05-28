package cmkblockparsers

import (
	"strconv"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/blockparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type ListStartParser struct {
}

func NewListStartParser() *ListStartParser {
	return &ListStartParser{}
}

func (p *ListStartParser) Start(cursor *common.LineCursor, ctx *blockparsers.Context) []blockparsers.ContinueParser {
	listType := cmkblocknodes.BulletListType
	mark := cursor.Mark()
	markerLength := 1
	minIndent := cursor.Indent()
	startNumber := 0
	numberSuffix := rune(0)
	parentNode := ctx.ContinueParserList().CurrentContinuable().Node()

	cursor.AdvanceToNextMark()

	if cursor.Current() == '-' || cursor.Current() == '+' || cursor.Current() == '*' {
		if cursor.Advance(1) != 0 && cursor.AdvanceSpaces(1) != 1 {
			return nil
		}
	} else if markerLength, startNumber, numberSuffix = p.parseListItemOrderedListMarker(cursor.Tail()); markerLength > 0 {
		listType = cmkblocknodes.OrderedListType
		if cursor.Advance(markerLength) != 0 && cursor.AdvanceSpaces(1) != 1 {
			return nil
		}
	} else {
		return nil
	}

	if parentNode.Is(blocknodes.Paragraph) {
		if cursor.IsBlank() || (listType == cmkblocknodes.OrderedListType && startNumber != 1) {
			return nil
		}
	}

	if cursor.IsBlank() || cursor.Indent() >= 4 {
		minIndent += markerLength + 1
	} else {
		minIndent += markerLength + 1 + cursor.Indent()
	}

	if parentNode.Is(cmkblocknodes.List) {
		if listParser, ok := ctx.ContinueParserList().CurrentContinuable().(*ListContinueParser); ok && parentNode.FirstChild != nil {
			if listParser.listType != listType ||
				(listType == cmkblocknodes.BulletListType && mark != listParser.mark) ||
				(listType == cmkblocknodes.OrderedListType && numberSuffix != listParser.numberSuffix) {
				return []blockparsers.ContinueParser{
					NewListContinueParser(listType, mark, startNumber, numberSuffix),
					NewListItemContinueParser(listType, mark, minIndent),
				}
			}
		}
		return []blockparsers.ContinueParser{
			NewListItemContinueParser(listType, mark, minIndent),
		}
	}

	return []blockparsers.ContinueParser{
		NewListContinueParser(listType, mark, startNumber, numberSuffix),
		NewListItemContinueParser(listType, mark, minIndent),
	}
}

func (p *ListStartParser) BeforeAddNode(continueParser blockparsers.ContinueParser, ctx *blockparsers.Context) {
}

func (p *ListStartParser) parseListItemOrderedListMarker(text string) (markerLength, startNumber int, numberSuffix rune) {
	numberCount := 0

	for _, c := range text {
		if '0' <= c && c <= '9' {
			numberCount++
			if numberCount > 9 {
				return markerLength, startNumber, numberSuffix
			}
			continue
		}
		if numberCount > 0 {
			numberSuffix = c
		}
		break
	}

	if numberCount == 0 || (numberSuffix != '.' && numberSuffix != ')') {
		return 0, startNumber, numberSuffix
	}

	markerLength = numberCount + 1
	startNumber, _ = strconv.Atoi(text[:numberCount])

	return markerLength, startNumber, numberSuffix
}

type ListContinueParser struct {
	node         *ast.Node
	listType     cmkblocknodes.ListType
	mark         rune
	isTight      bool
	startNumber  int
	numberSuffix rune
}

func NewListContinueParser(listType cmkblocknodes.ListType, mark rune, startNumber int, numberSuffix rune) *ListContinueParser {
	return &ListContinueParser{
		node:         cmkblocknodes.NewListNode(listType, mark, startNumber, numberSuffix),
		listType:     listType,
		mark:         mark,
		isTight:      true,
		startNumber:  startNumber,
		numberSuffix: numberSuffix,
	}
}

func (p *ListContinueParser) Node() *ast.Node {
	return p.node
}

func (p *ListContinueParser) IsContainer() bool {
	return true
}

func (p *ListContinueParser) CanAddLazyContinuationLine() bool {
	return false
}

func (p *ListContinueParser) ShouldParseInlineNodes() bool {
	return false
}

func (p *ListContinueParser) Continue(cursor *common.LineCursor, ctx *blockparsers.Context) blockparsers.ContinueType {
	return blockparsers.Continue
}

func (p *ListContinueParser) AddLine(line string) {
}

func (p *ListContinueParser) CanAddNode(node *ast.Node) bool {
	if !node.Is(cmkblocknodes.ListItem) {
		return false
	}

	if p.isTight && p.node.LastChild != nil && node.StartLineNumber-p.node.LastChild.EndLineNumber > 1 {
		p.isTight = false
	}

	return true
}

func (p *ListContinueParser) Close(ctx *blockparsers.Context) {
	if p.isTight == true {
		for _, child := range p.node.Children() {
			if child.Data.(*cmkblocknodes.ListItemData).IsTight == false {
				p.isTight = false
				break
			}
		}
	}

	p.node.Data.(*cmkblocknodes.ListData).IsTight = p.isTight
}

func (p *ListContinueParser) ParseInlineNodes(mainInlineParser inlineparsers.MainInlineParserInterface) {
}

type ListItemContinueParser struct {
	node      *ast.Node
	listType  cmkblocknodes.ListType
	mark      rune
	minIndent int
	isTight   bool
}

func NewListItemContinueParser(listType cmkblocknodes.ListType, mark rune, minIndent int) *ListItemContinueParser {
	return &ListItemContinueParser{
		node:      cmkblocknodes.NewListItemNode(listType, mark),
		listType:  listType,
		mark:      mark,
		minIndent: minIndent,
		isTight:   true,
	}
}

func (p *ListItemContinueParser) Node() *ast.Node {
	return p.node
}

func (p *ListItemContinueParser) IsContainer() bool {
	return true
}

func (p *ListItemContinueParser) CanAddLazyContinuationLine() bool {
	return false
}

func (p *ListItemContinueParser) ShouldParseInlineNodes() bool {
	return false
}

func (p *ListItemContinueParser) Continue(cursor *common.LineCursor, ctx *blockparsers.Context) blockparsers.ContinueType {
	if cursor.IsBlank() {
		if p.node.FirstChild == nil {
			return blockparsers.Discontinue
		}
		return blockparsers.Continue
	}

	if cursor.Indent() >= p.minIndent {
		cursor.AdvanceSpaces(p.minIndent)
		return blockparsers.Continue
	}

	return blockparsers.Discontinue
}

func (p *ListItemContinueParser) AddLine(line string) {
}

func (p *ListItemContinueParser) CanAddNode(node *ast.Node) bool {
	if node.Is(cmkblocknodes.ListItem) {
		return false
	}

	if p.isTight && p.node.LastChild != nil && node.StartLineNumber-p.node.LastChild.EndLineNumber > 1 {
		p.isTight = false
	}

	return true
}

func (p *ListItemContinueParser) Close(ctx *blockparsers.Context) {
	p.node.Data.(*cmkblocknodes.ListItemData).IsTight = p.isTight

	if p.node.LastChild != nil {
		p.node.SetLineNumber(p.node.LastChild.EndLineNumber)
	}
}

func (p *ListItemContinueParser) ParseInlineNodes(mainInlineParser inlineparsers.MainInlineParserInterface) {
}

type CommonMarkRenderParagraphTagDecisionMaker struct {
}

func (m *CommonMarkRenderParagraphTagDecisionMaker) ShouldRender(n *ast.Node) bool {
	if n.Parent != nil && n.Parent.Parent != nil {
		if n.Parent.Is(cmkblocknodes.ListItem) && n.Parent.Parent.Data.(*cmkblocknodes.ListData).IsTight {
			return false
		}
	}
	return true
}
