package cmkinlinenodes

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_NewHardLineBreakNode(t *testing.T) {
	node := NewHardLineBreakNode()

	assert.Equal(t, ast.NodeTypeInline, node.Type)
	assert.Equal(t, HardLineBreak, node.Code)
	assert.Equal(t, '\n', node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 0, node.StartLineNumber)
	assert.Equal(t, 0, node.EndLineNumber)
	assert.Nil(t, node.Data)
}
