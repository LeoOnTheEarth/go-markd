package cmkblocknodes

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_NewThematicBreakNode(t *testing.T) {
	node := NewThematicBreakNode('-')

	assert.Equal(t, ast.NodeTypeBlock, node.Type)
	assert.Equal(t, ThematicBreak, node.Code)
	assert.Equal(t, '-', node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 0, node.StartLineNumber)
	assert.Equal(t, 0, node.EndLineNumber)
	assert.Nil(t, node.Data)
}
