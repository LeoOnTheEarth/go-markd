package blocknodes

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_NewDocumentNode(t *testing.T) {
	node := NewDocumentNode()

	assert.Equal(t, ast.NodeTypeBlock, node.Type)
	assert.Equal(t, Document, node.Code)
	assert.Equal(t, rune(0), node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 1, node.StartLineNumber)
	assert.Equal(t, 1, node.EndLineNumber)
	assert.Nil(t, node.Data)
}
