package blocknodes

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_NewIndentedCodeNode(t *testing.T) {
	node := NewIndentedCodeNode()

	assert.Equal(t, ast.NodeTypeBlock, node.Type)
	assert.Equal(t, IndentedCode, node.Code)
	assert.Equal(t, rune(0), node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 0, node.StartLineNumber)
	assert.Equal(t, 0, node.EndLineNumber)
	assert.Nil(t, node.Data)
}
