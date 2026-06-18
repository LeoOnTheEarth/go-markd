package gfmblocknodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

const (
	Table         ast.NodeCode = 3101
	TableHeadRow  ast.NodeCode = 3102
	TableHeadCell ast.NodeCode = 3103
	TableBodyRow  ast.NodeCode = 3104
	TableBodyCell ast.NodeCode = 3105
)

func Names() map[ast.NodeCode]string {
	return map[ast.NodeCode]string{
		Table:         "Table",
		TableHeadRow:  "TableHeadRow",
		TableHeadCell: "TableHeadCell",
		TableBodyRow:  "TableBodyRow",
		TableBodyCell: "TableBodyCell",
	}
}
