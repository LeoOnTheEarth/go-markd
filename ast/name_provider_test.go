package ast

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_NameProvider(t *testing.T) {
	var blockNode1 NodeCode = 101
	var blockNode2 NodeCode = 102
	var blockNode3 NodeCode = 103
	var blockNode4 NodeCode = 104
	var inlineNode1 NodeCode = 201
	var inlineNode2 NodeCode = 202
	var inlineNode3 NodeCode = 203
	var inlineNode4 NodeCode = 204

	names := map[NodeCode]string{
		blockNode1:  "blockNode1",
		blockNode2:  "blockNode2",
		inlineNode1: "inlineNode1",
		inlineNode2: "inlineNode2",
	}
	provider1 := NewNodeNameProvider()
	provider1.Add(names)

	assert.NotNil(t, provider1.names)
	assert.Equal(t, 4, len(provider1.names))
	assert.Equal(t, "blockNode1", provider1.Name(blockNode1))
	assert.Equal(t, "blockNode2", provider1.Name(blockNode2))
	assert.Equal(t, "103", provider1.Name(blockNode3))
	assert.Equal(t, "104", provider1.Name(blockNode4))
	assert.Equal(t, "inlineNode1", provider1.Name(inlineNode1))
	assert.Equal(t, "inlineNode2", provider1.Name(inlineNode2))
	assert.Equal(t, "203", provider1.Name(inlineNode3))
	assert.Equal(t, "204", provider1.Name(inlineNode4))

	names = map[NodeCode]string{
		blockNode2:  "blockNode2(overwrite)",
		blockNode4:  "blockNode4",
		inlineNode4: "inlineNode4",
	}
	provider1.Add(names)

	assert.NotNil(t, provider1.names)
	assert.Equal(t, 6, len(provider1.names))
	assert.Equal(t, "blockNode1", provider1.Name(blockNode1))
	assert.Equal(t, "blockNode2(overwrite)", provider1.Name(blockNode2))
	assert.Equal(t, "103", provider1.Name(blockNode3))
	assert.Equal(t, "blockNode4", provider1.Name(blockNode4))
	assert.Equal(t, "inlineNode1", provider1.Name(inlineNode1))
	assert.Equal(t, "inlineNode2", provider1.Name(inlineNode2))
	assert.Equal(t, "203", provider1.Name(inlineNode3))
	assert.Equal(t, "inlineNode4", provider1.Name(inlineNode4))

	provider2 := NewNodeNameProvider()

	assert.NotNil(t, provider2.names)
	assert.Zero(t, len(provider2.names))
	assert.Equal(t, "101", provider2.Name(blockNode1))
	assert.Equal(t, "102", provider2.Name(blockNode2))
	assert.Equal(t, "103", provider2.Name(blockNode3))
	assert.Equal(t, "104", provider2.Name(blockNode4))
	assert.Equal(t, "201", provider2.Name(inlineNode1))
	assert.Equal(t, "202", provider2.Name(inlineNode2))
	assert.Equal(t, "203", provider2.Name(inlineNode3))
	assert.Equal(t, "204", provider2.Name(inlineNode4))
}
