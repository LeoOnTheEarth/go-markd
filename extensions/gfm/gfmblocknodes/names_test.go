package gfmblocknodes

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_Names(t *testing.T) {
	name, ok := Names()[Table]
	assert.True(t, ok)
	assert.Equal(t, "Table", name)

	name, ok = Names()[TableHeadRow]
	assert.True(t, ok)
	assert.Equal(t, "TableHeadRow", name)

	name, ok = Names()[TableHeadCell]
	assert.True(t, ok)
	assert.Equal(t, "TableHeadCell", name)

	name, ok = Names()[TableBodyRow]
	assert.True(t, ok)
	assert.Equal(t, "TableBodyRow", name)

	name, ok = Names()[TableBodyCell]
	assert.True(t, ok)
	assert.Equal(t, "TableBodyCell", name)

	var code ast.NodeCode = 9999
	name, ok = Names()[code]
	assert.False(t, ok)
	assert.Equal(t, "", name)
}
