package gfmblocknodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

type TableAlign uint8

const (
	TableAlignCenter TableAlign = 1
	TableAlignLeft   TableAlign = 2
	TableAlignRight  TableAlign = 3
)

type TableData struct {
	ColumnCount int
	Aligns      []TableAlign
}

func NewTableData(aligns []TableAlign) *TableData {
	data := &TableData{
		ColumnCount: len(aligns),
		Aligns:      make([]TableAlign, len(aligns)),
	}

	for i, align := range aligns {
		data.Aligns[i] = align
	}

	return data
}

func NewTableNode() *ast.Node {
	return ast.NewBlockNode('|', Table)
}

func NewTableHeadRowNode(lineNumber int) *ast.Node {
	node := ast.NewBlockNode('|', TableHeadRow)
	node.SetLineNumber(lineNumber)
	return node
}

func NewTableHeadCellNode(lineNumber int) *ast.Node {
	node := ast.NewBlockNode('|', TableHeadCell)
	node.SetLineNumber(lineNumber)
	return node
}

func NewTableBodyRowNode(lineNumber int) *ast.Node {
	node := ast.NewBlockNode('|', TableBodyRow)
	node.SetLineNumber(lineNumber)
	return node
}

func NewTableBodyCellNode(lineNumber int) *ast.Node {
	node := ast.NewBlockNode('|', TableBodyCell)
	node.SetLineNumber(lineNumber)
	return node
}
