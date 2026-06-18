package gfminlinenodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

const (
	Strikethrough ast.NodeCode = 3201
	TaskListItem  ast.NodeCode = 3202
)

func Names() map[ast.NodeCode]string {
	return map[ast.NodeCode]string{
		Strikethrough: "Strikethrough",
		TaskListItem:  "TaskListItem",
	}
}
