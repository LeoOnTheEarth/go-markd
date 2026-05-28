package cmkblocknodes

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_NewFencedCodeNode(t *testing.T) {
	var data *FencedCodeData

	node := NewFencedCodeNode('`', "go")

	assert.Equal(t, ast.NodeTypeBlock, node.Type)
	assert.Equal(t, FencedCode, node.Code)
	assert.Equal(t, '`', node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 0, node.StartLineNumber)
	assert.Equal(t, 0, node.EndLineNumber)
	assert.IsType(t, data, node.Data)

	data = node.Data.(*FencedCodeData)

	assert.Equal(t, "go", data.Language)
	assert.Equal(t, "", data.Info)
}

func Test_NewFencedCodeNode_WithEscapedPunctuationLanguage(t *testing.T) {
	var data *FencedCodeData

	node := NewFencedCodeNode('`', `cmd\.bash`)

	assert.Equal(t, ast.NodeTypeBlock, node.Type)
	assert.Equal(t, FencedCode, node.Code)
	assert.Equal(t, '`', node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 0, node.StartLineNumber)
	assert.Equal(t, 0, node.EndLineNumber)
	assert.IsType(t, data, node.Data)

	data = node.Data.(*FencedCodeData)

	assert.Equal(t, "cmd.bash", data.Language)
	assert.Equal(t, "", data.Info)
}

func Test_NewFencedCodeNode_WithExtraInfo(t *testing.T) {
	var data *FencedCodeData

	node := NewFencedCodeNode('~', `go {"foo":"bar"}`)

	assert.Equal(t, ast.NodeTypeBlock, node.Type)
	assert.Equal(t, FencedCode, node.Code)
	assert.Equal(t, '~', node.Mark)
	assert.Equal(t, "", node.Text)
	assert.Equal(t, 0, node.StartLineNumber)
	assert.Equal(t, 0, node.EndLineNumber)
	assert.IsType(t, data, node.Data)

	data = node.Data.(*FencedCodeData)

	assert.Equal(t, "go", data.Language)
	assert.Equal(t, `{"foo":"bar"}`, data.Info)
}
