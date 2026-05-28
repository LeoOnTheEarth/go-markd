package cmkblocknodes

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_NewListNode_ForBulletListType(t *testing.T) {
	var data *ListData

	node := NewListNode(BulletListType, '-', 0, rune(0))

	assert.Equal(t, ast.NodeTypeBlock, node.Type)
	assert.Equal(t, List, node.Code)
	assert.Equal(t, '-', node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 0, node.StartLineNumber)
	assert.Equal(t, 0, node.EndLineNumber)
	assert.IsType(t, data, node.Data)

	data = node.Data.(*ListData)

	assert.Equal(t, BulletListType, data.ListType)
	assert.Equal(t, true, data.IsTight)
	assert.Equal(t, 0, data.StartNumber)
	assert.Equal(t, rune(0), data.NumberSuffix)
}

func Test_NewListNode_ForOrderedListType(t *testing.T) {
	var data *ListData

	node := NewListNode(OrderedListType, '1', 1, '.')

	assert.Equal(t, ast.NodeTypeBlock, node.Type)
	assert.Equal(t, List, node.Code)
	assert.Equal(t, '1', node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 0, node.StartLineNumber)
	assert.Equal(t, 0, node.EndLineNumber)
	assert.IsType(t, data, node.Data)

	data = node.Data.(*ListData)

	assert.Equal(t, OrderedListType, data.ListType)
	assert.Equal(t, true, data.IsTight)
	assert.Equal(t, 1, data.StartNumber)
	assert.Equal(t, '.', data.NumberSuffix)
}

func Test_NewListItemNode_ForBulletListType(t *testing.T) {
	var data *ListItemData

	node := NewListItemNode(BulletListType, '-')

	assert.Equal(t, ast.NodeTypeBlock, node.Type)
	assert.Equal(t, ListItem, node.Code)
	assert.Equal(t, '-', node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 0, node.StartLineNumber)
	assert.Equal(t, 0, node.EndLineNumber)
	assert.IsType(t, data, node.Data)

	data = node.Data.(*ListItemData)

	assert.Equal(t, BulletListType, data.ListType)
	assert.Equal(t, true, data.IsTight)
}

func Test_NewListItemNode_ForOrderedListType(t *testing.T) {
	var data *ListItemData

	node := NewListItemNode(OrderedListType, '1')

	assert.Equal(t, ast.NodeTypeBlock, node.Type)
	assert.Equal(t, ListItem, node.Code)
	assert.Equal(t, '1', node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 0, node.StartLineNumber)
	assert.Equal(t, 0, node.EndLineNumber)
	assert.IsType(t, data, node.Data)

	data = node.Data.(*ListItemData)

	assert.Equal(t, OrderedListType, data.ListType)
	assert.Equal(t, true, data.IsTight)
}
