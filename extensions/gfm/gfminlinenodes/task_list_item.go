package gfminlinenodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

const (
	TaskListItemNotChecked = "0"
	TaskListItemChecked    = "1"
)

func NewTaskListItemNode(checked bool) *ast.Node {
	if checked {
		return ast.NewInlineNode('[', TaskListItem, TaskListItemChecked)
	}
	return ast.NewInlineNode('[', TaskListItem, TaskListItemNotChecked)
}
