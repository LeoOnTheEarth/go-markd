package cmkblocknodes

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_Names(t *testing.T) {
	name, ok := Names()[ThematicBreak]
	assert.True(t, ok)
	assert.Equal(t, "ThematicBreak", name)

	name, ok = Names()[Heading]
	assert.True(t, ok)
	assert.Equal(t, "Heading", name)

	name, ok = Names()[FencedCode]
	assert.True(t, ok)
	assert.Equal(t, "FencedCode", name)

	name, ok = Names()[HTML]
	assert.True(t, ok)
	assert.Equal(t, "HTML", name)

	name, ok = Names()[BlockQuote]
	assert.True(t, ok)
	assert.Equal(t, "BlockQuote", name)

	name, ok = Names()[List]
	assert.True(t, ok)
	assert.Equal(t, "List", name)

	name, ok = Names()[ListItem]
	assert.True(t, ok)
	assert.Equal(t, "ListItem", name)

	var code ast.NodeCode = 9999
	name, ok = Names()[code]
	assert.False(t, ok)
	assert.Equal(t, "", name)
}
