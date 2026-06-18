package gfminlineparsers

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/gfm/gfminlinenodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type TaskListItemParser struct {
}

func NewTaskListItemParser() *TaskListItemParser {
	return &TaskListItemParser{}
}

func (p *TaskListItemParser) Parse(cursor *common.Cursor, ctx *inlineparsers.Context) *ast.Node {
	if ctx.ParentNode() != nil &&
		ctx.ParentNode().Parent != nil &&
		ctx.ParentNode().Parent.Code == cmkblocknodes.ListItem &&
		ctx.ParentNode().FirstChild == nil &&
		cursor.Current() == '[' {
		content := cursor.Tail()

		if len(content) >= 3 {
			checked := false

			if content[:3] == "[ ]" {
			} else if content[:3] == "[x]" {
				checked = true
			} else {
				return nil
			}

			for i := 3; i < len(content); i++ {
				if content[i] == '\n' {
					return nil
				} else if content[i] != ' ' && content[i] != '\t' {
					cursor.AdvanceTo(cursor.Index() + i - 1)
					return gfminlinenodes.NewTaskListItemNode(checked)
				}
			}
		}
	}

	return nil
}
