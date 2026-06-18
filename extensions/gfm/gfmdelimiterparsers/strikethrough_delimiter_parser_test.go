package gfmdelimiterparsers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkdelimiters"
	"github.com/LeoOnTheEarth/go-markd/extensions/gfm/gfminlinenodes"

	"github.com/stretchr/testify/assert"
)

func Test_StrikethroughDelimiterParser_Parse(t *testing.T) {
	parser := NewStrikethroughDelimiterParser()

	// ~foo~
	openerNode := inlinenodes.NewTextNode("~")
	opener := ast.NewDelimiter(cmkdelimiters.Emphasis, '~', 1, true, false, true, false, '\n', 'f', 0, openerNode)
	closerNode := inlinenodes.NewTextNode("~")
	closer := ast.NewDelimiter(cmkdelimiters.Emphasis, '~', 1, false, true, false, true, 'o', '\n', 4, closerNode)
	node1 := parser.Parse(opener, closer)

	if node1 == nil {
		assert.NotNil(t, node1)
	} else {
		assert.Equal(t, gfminlinenodes.Strikethrough, node1.Code)
		assert.Equal(t, '~', node1.Mark)
		assert.Equal(t, 0, opener.Length)
		assert.Equal(t, 0, closer.Length)
		assert.Equal(t, "", openerNode.Text)
		assert.Equal(t, "", closerNode.Text)
	}

	// ~~foo~~
	openerNode = inlinenodes.NewTextNode("~~")
	opener = ast.NewDelimiter(cmkdelimiters.Emphasis, '~', 2, true, false, true, false, '\n', 'f', 0, openerNode)
	closerNode = inlinenodes.NewTextNode("~~")
	closer = ast.NewDelimiter(cmkdelimiters.Emphasis, '~', 2, false, true, false, true, 'o', '\n', 5, closerNode)
	node2 := parser.Parse(opener, closer)

	if node2 == nil {
		assert.NotNil(t, node2)
	} else {
		assert.Equal(t, gfminlinenodes.Strikethrough, node2.Code)
		assert.Equal(t, '~', node2.Mark)
		assert.Equal(t, 0, opener.Length)
		assert.Equal(t, 0, closer.Length)
		assert.Equal(t, "", openerNode.Text)
		assert.Equal(t, "", closerNode.Text)
	}

	// ~~~foo~~~
	openerNode = inlinenodes.NewTextNode("~~~")
	opener = ast.NewDelimiter(cmkdelimiters.Emphasis, '~', 3, true, false, true, false, '\n', 'f', 0, openerNode)
	closerNode = inlinenodes.NewTextNode("~~~")
	closer = ast.NewDelimiter(cmkdelimiters.Emphasis, '~', 3, false, true, false, true, 'o', '\n', 6, closerNode)

	assert.Nil(t, parser.Parse(opener, closer))

	// ~foo~~
	openerNode = inlinenodes.NewTextNode("~")
	opener = ast.NewDelimiter(cmkdelimiters.Emphasis, '~', 1, true, false, true, false, '\n', 'f', 0, openerNode)
	closerNode = inlinenodes.NewTextNode("~~")
	closer = ast.NewDelimiter(cmkdelimiters.Emphasis, '~', 2, false, true, false, true, 'o', '\n', 4, closerNode)

	assert.Nil(t, parser.Parse(opener, closer))
}
