package gfminlinenodes

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_NewTaskListItemNode(t *testing.T) {
	node1 := NewTaskListItemNode(true)

	assert.Equal(t, ast.NodeTypeInline, node1.Type)
	assert.Equal(t, TaskListItem, node1.Code)
	assert.Equal(t, '[', node1.Mark)
	assert.Equal(t, TaskListItemChecked, node1.Text)
	assert.Equal(t, 0, node1.StartLineNumber)
	assert.Equal(t, 0, node1.EndLineNumber)
	assert.Nil(t, node1.Data)

	node2 := NewTaskListItemNode(false)

	assert.Equal(t, ast.NodeTypeInline, node2.Type)
	assert.Equal(t, TaskListItem, node2.Code)
	assert.Equal(t, '[', node2.Mark)
	assert.Equal(t, TaskListItemNotChecked, node2.Text)
	assert.Equal(t, 0, node2.StartLineNumber)
	assert.Equal(t, 0, node2.EndLineNumber)
	assert.Nil(t, node2.Data)
}
