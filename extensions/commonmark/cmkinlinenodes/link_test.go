package cmkinlinenodes

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_NewLinkNode(t *testing.T) {
	var data *LinkData

	node := NewLinkNode("/url", "title")

	assert.Equal(t, ast.NodeTypeInline, node.Type)
	assert.Equal(t, Link, node.Code)
	assert.Equal(t, '[', node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 0, node.StartLineNumber)
	assert.Equal(t, 0, node.EndLineNumber)
	assert.IsType(t, data, node.Data)

	data = node.Data.(*LinkData)

	assert.Equal(t, "/url", data.Destination)
	assert.Equal(t, "title", data.Title)
}
