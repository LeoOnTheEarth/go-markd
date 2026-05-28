package cmkinlinenodes

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_NewEmphasisNode(t *testing.T) {
	node := NewEmphasisNode('*')

	assert.Equal(t, ast.NodeTypeInline, node.Type)
	assert.Equal(t, Emphasis, node.Code)
	assert.Equal(t, '*', node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 0, node.StartLineNumber)
	assert.Equal(t, 0, node.EndLineNumber)
	assert.Nil(t, node.Data)
}
