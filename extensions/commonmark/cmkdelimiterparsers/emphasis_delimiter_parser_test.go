package cmkdelimiterparsers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkdelimiters"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"

	"github.com/stretchr/testify/assert"
)

func Test_EmphasisDelimiterParser_Parse(t *testing.T) {
	// ***foo***
	parser := NewEmphasisDelimiterParser()
	openerNode := inlinenodes.NewTextNode("***")
	opener := ast.NewDelimiter(cmkdelimiters.Emphasis, '*', 3, true, true, true, true, rune(0), 'f', 0, openerNode)
	closerNode := inlinenodes.NewTextNode("***")
	closer := ast.NewDelimiter(cmkdelimiters.Emphasis, '*', 3, true, true, true, true, 'o', ' ', 6, closerNode)
	node1 := parser.Parse(opener, closer)

	if node1 == nil {
		assert.NotNil(t, node1)
	} else {
		assert.Equal(t, cmkinlinenodes.Strong, node1.Code)
		assert.Equal(t, 1, opener.Length)
		assert.Equal(t, 1, closer.Length)
		assert.Equal(t, "*", openerNode.Text)
		assert.Equal(t, "*", closerNode.Text)
	}

	node2 := parser.Parse(opener, closer)

	if node2 == nil {
		assert.NotNil(t, node2)
	} else {
		assert.Equal(t, cmkinlinenodes.Emphasis, node2.Code)
		assert.Equal(t, 0, opener.Length)
		assert.Equal(t, 0, closer.Length)
		assert.Equal(t, "", openerNode.Text)
		assert.Equal(t, "", closerNode.Text)
	}

	node3 := parser.Parse(opener, closer)

	assert.Nil(t, node3)
}
