package gfmblocknodes

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_NewTableData(t *testing.T) {
	data := NewTableData([]TableAlign{
		TableAlignLeft,
		TableAlignRight,
		TableAlignCenter,
	})

	assert.Equal(t, 3, data.ColumnCount)
	assert.Equal(t, TableAlignLeft, data.Aligns[0])
	assert.Equal(t, TableAlignRight, data.Aligns[1])
	assert.Equal(t, TableAlignCenter, data.Aligns[2])
}

func Test_NewTableNode(t *testing.T) {
	node := NewTableNode()

	assert.Equal(t, ast.NodeTypeBlock, node.Type)
	assert.Equal(t, Table, node.Code)
	assert.Equal(t, '|', node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 0, node.StartLineNumber)
	assert.Equal(t, 0, node.EndLineNumber)
	assert.Nil(t, node.Data)
}

func Test_NewTableHeadNode(t *testing.T) {
	node := NewTableHeadRowNode(1)

	assert.Equal(t, ast.NodeTypeBlock, node.Type)
	assert.Equal(t, TableHeadRow, node.Code)
	assert.Equal(t, '|', node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 1, node.StartLineNumber)
	assert.Equal(t, 1, node.EndLineNumber)
	assert.Nil(t, node.Data)
}

func Test_NewTableHeadCellNode(t *testing.T) {
	node := NewTableHeadCellNode(1)

	assert.Equal(t, ast.NodeTypeBlock, node.Type)
	assert.Equal(t, TableHeadCell, node.Code)
	assert.Equal(t, '|', node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 1, node.StartLineNumber)
	assert.Equal(t, 1, node.EndLineNumber)
	assert.Nil(t, node.Data)
}

func Test_NewTableBodyRowNode(t *testing.T) {
	node := NewTableBodyRowNode(1)

	assert.Equal(t, ast.NodeTypeBlock, node.Type)
	assert.Equal(t, TableBodyRow, node.Code)
	assert.Equal(t, '|', node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 1, node.StartLineNumber)
	assert.Equal(t, 1, node.EndLineNumber)
	assert.Nil(t, node.Data)
}

func Test_NewTableBodyCellNode(t *testing.T) {
	node := NewTableBodyCellNode(1)

	assert.Equal(t, ast.NodeTypeBlock, node.Type)
	assert.Equal(t, TableBodyCell, node.Code)
	assert.Equal(t, '|', node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 1, node.StartLineNumber)
	assert.Equal(t, 1, node.EndLineNumber)
	assert.Nil(t, node.Data)
}
