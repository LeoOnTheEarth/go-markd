package gfminlinenodes

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_Names(t *testing.T) {
	name, ok := Names()[Strikethrough]
	assert.True(t, ok)
	assert.Equal(t, "Strikethrough", name)

	name, ok = Names()[TaskListItem]
	assert.True(t, ok)
	assert.Equal(t, "TaskListItem", name)

	var code ast.NodeCode = 9999
	name, ok = Names()[code]
	assert.False(t, ok)
	assert.Equal(t, "", name)
}
