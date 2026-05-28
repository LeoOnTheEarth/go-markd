package cmkinlinenodes

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_NewCodeSpanNode(t *testing.T) {
	node := NewCodeSpanNode("foo")

	assert.Equal(t, ast.NodeTypeInline, node.Type)
	assert.Equal(t, CodeSpan, node.Code)
	assert.Equal(t, '`', node.Mark)
	assert.Equal(t, "foo", node.Text)
	assert.Equal(t, 0, node.StartLineNumber)
	assert.Equal(t, 0, node.EndLineNumber)
	assert.Nil(t, node.Data)
}
