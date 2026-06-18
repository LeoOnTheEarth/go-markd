package gfminlinerenderers

import (
	"fmt"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/extensions/gfm/gfminlinenodes"
)

type TaskListItemRenderer struct {
}

func NewTaskListItemRenderer() *TaskListItemRenderer {
	return &TaskListItemRenderer{}
}

func (r *TaskListItemRenderer) Render(node *ast.Node) string {
	checkedText := `checked="" `
	if node.Text == gfminlinenodes.TaskListItemNotChecked {
		checkedText = ""
	}

	return fmt.Sprintf(`<input %sdisabled="" type="checkbox"> `, checkedText)
}
