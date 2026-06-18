package gfminlinenodes

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_NewStrikethroughNode(t *testing.T) {
	node := NewStrikethroughNode()

	assert.Equal(t, ast.NodeTypeInline, node.Type)
	assert.Equal(t, Strikethrough, node.Code)
	assert.Equal(t, '~', node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 0, node.StartLineNumber)
	assert.Equal(t, 0, node.EndLineNumber)
	assert.Nil(t, node.Data)
}
