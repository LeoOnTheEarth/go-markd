package cmkblocknodes

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_NewHeadingNode(t *testing.T) {
	var data *HeadingData

	node := NewHeadingNode('=', 1)

	assert.Equal(t, ast.NodeTypeBlock, node.Type)
	assert.Equal(t, Heading, node.Code)
	assert.Equal(t, '=', node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 0, node.StartLineNumber)
	assert.Equal(t, 0, node.EndLineNumber)
	assert.IsType(t, data, node.Data)

	data = node.Data.(*HeadingData)

	assert.Equal(t, 1, data.Level)
}
