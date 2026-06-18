package gfmblockparsers

import (
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/gfm/gfmblocknodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/blockparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type TableStartParser struct {
}

func NewTableStartParser() *TableStartParser {
	return &TableStartParser{}
}

func (p *TableStartParser) Start(cursor *common.LineCursor, ctx *blockparsers.Context) []blockparsers.ContinueParser {
	if !ctx.ContinueParserList().CurrentContinuable().Node().Is(blocknodes.Paragraph) ||
		(cursor.Mark() != '|' && cursor.Mark() != '-' && cursor.Mark() != ':') {
		return nil
	}

	cursor.AdvanceToNextMark()

	aligns := p.parseAligns(cursor.Tail())

	if aligns == nil {
		return nil
	}

	headLine := ctx.ContinueParserList().CurrentContinuable().(*blockparsers.ParagraphContinueParser).LastLine()
	headCells := parseTableCells(headLine)

	if len(aligns) != len(headCells) {
		return nil
	}

	ctx.ContinueParserList().CurrentContinuable().(*blockparsers.ParagraphContinueParser).PopLine()

	cursor.AdvanceToEnd()

	continueParser := NewTableContinueParser(aligns, headCells)
	continueParser.Node().StartLineNumber = cursor.LineNumber() - 1

	return []blockparsers.ContinueParser{continueParser}
}

func (p *TableStartParser) parseAligns(line string) (aligns []gfmblocknodes.TableAlign) {
	trimmed, hasEscapedEndPipe := trimTableLine(line)
	if hasEscapedEndPipe {
		return nil
	}

	startIndex := 0

	for i, c := range trimmed {
		if c == '|' {
			if ok, align := p.parseAlign(strings.TrimSpace(trimmed[startIndex:i])); ok {
				aligns = append(aligns, align)
			} else {
				return nil
			}

			startIndex = i + 1
		}
	}

	if ok, align := p.parseAlign(strings.TrimSpace(trimmed[startIndex:])); ok {
		aligns = append(aligns, align)
	} else {
		return nil
	}

	return aligns
}

func (p *TableStartParser) parseAlign(line string) (ok bool, align gfmblocknodes.TableAlign) {
	leftColon := false
	rightColon := false
	startIndex := 0
	endIndex := len(line) - 1
	dashCount := 0

	if len(line) > 0 {
		leftColon = line[startIndex] == ':'
		rightColon = line[endIndex] == ':'
	}

	if leftColon == true {
		startIndex++
	}

	if rightColon == true {
		endIndex--
	}

	if leftColon == true && rightColon == true {
		align = gfmblocknodes.TableAlignCenter
	} else if rightColon == true {
		align = gfmblocknodes.TableAlignRight
	} else {
		align = gfmblocknodes.TableAlignLeft
	}

	for i := startIndex; i <= endIndex; i++ {
		if line[i] != '-' {
			return false, align
		}
		dashCount++
	}

	return dashCount > 0, align
}

func (p *TableStartParser) BeforeAddNode(continueParser blockparsers.ContinueParser, ctx *blockparsers.Context) {
}

type TableContinueParser struct {
	node      *ast.Node
	aligns    []gfmblocknodes.TableAlign
	headCells []string
	bodyCells [][]string
}

func NewTableContinueParser(aligns []gfmblocknodes.TableAlign, headCells []string) *TableContinueParser {
	node := gfmblocknodes.NewTableNode()
	node.Data = gfmblocknodes.NewTableData(aligns)

	return &TableContinueParser{
		node:      node,
		aligns:    aligns,
		headCells: headCells,
	}
}

func (p *TableContinueParser) Node() *ast.Node {
	return p.node
}

func (p *TableContinueParser) IsContainer() bool {
	return false
}

func (p *TableContinueParser) CanAddLazyContinuationLine() bool {
	return true
}

func (p *TableContinueParser) ShouldParseInlineNodes() bool {
	return true
}

func (p *TableContinueParser) Continue(cursor *common.LineCursor, ctx *blockparsers.Context) blockparsers.ContinueType {
	if strings.IndexByte(cursor.Tail(), '|') == -1 {
		return blockparsers.Discontinue
	}
	return blockparsers.Continue
}

func (p *TableContinueParser) AddLine(line string) {
	if line != "" {
		p.bodyCells = append(p.bodyCells, parseTableCells(line))
	}
}

func (p *TableContinueParser) CanAddNode(node *ast.Node) bool {
	return false
}

func (p *TableContinueParser) Close(ctx *blockparsers.Context) {
}

func (p *TableContinueParser) ParseInlineNodes(mainInlineParser inlineparsers.MainInlineParserInterface) {
	headRowNode := gfmblocknodes.NewTableHeadRowNode(p.Node().StartLineNumber)
	p.node.AddChild(headRowNode)

	for _, cell := range p.headCells {
		headCellNode := gfmblocknodes.NewTableHeadCellNode(p.Node().StartLineNumber)
		headRowNode.AddChild(headCellNode)
		mainInlineParser.Parse(cell, headCellNode)
	}

	if len(p.bodyCells) > 0 {
		lineNumber := p.Node().StartLineNumber + 2

		for _, cells := range p.bodyCells {
			bodyRowNode := gfmblocknodes.NewTableBodyRowNode(lineNumber)
			p.node.AddChild(bodyRowNode)

			for i, cell := range cells {
				if i >= len(p.aligns) {
					break
				}
				bodyRowCellNode := gfmblocknodes.NewTableBodyCellNode(lineNumber)
				bodyRowNode.AddChild(bodyRowCellNode)
				mainInlineParser.Parse(cell, bodyRowCellNode)
			}

			for i := len(cells); i < len(p.aligns); i++ {
				bodyRowCellNode := gfmblocknodes.NewTableBodyCellNode(lineNumber)
				bodyRowNode.AddChild(bodyRowCellNode)
			}

			lineNumber++
		}
	}

	p.node.Data = gfmblocknodes.NewTableData(p.aligns)
}

func parseTableCells(line string) (cells []string) {
	trimmed, _ := trimTableLine(line)
	escaped := false
	sb := strings.Builder{}

	for i, c := range trimmed {
		if c == '\\' && i+1 < len(trimmed) && trimmed[i+1] == '|' {
			escaped = true
			continue
		} else if c == '|' && escaped == false {
			cells = append(cells, strings.TrimSpace(sb.String()))
			sb.Reset()
		} else {
			escaped = false
			sb.WriteRune(c)
		}
	}

	cells = append(cells, strings.TrimSpace(sb.String()))

	return cells
}

// Remove leading/trailing spaces/tabs, then remove leading/trailing pipes (`|`).
func trimTableLine(line string) (trimmed string, hasEscapedEndPipe bool) {
	line = strings.TrimSpace(line)

	if len(line) > 0 {
		start := 0
		end := len(line)

		if line[0] == '|' {
			start = 1
		}

		if line[len(line)-1] == '|' {
			end = len(line) - 1
			if len(line) >= 2 && line[len(line)-2] == '\\' {
				end = len(line)
				hasEscapedEndPipe = true
			}
			if end < start {
				end = start
			}
		}

		trimmed = strings.TrimSpace(line[start:end])
	}

	return trimmed, hasEscapedEndPipe
}
