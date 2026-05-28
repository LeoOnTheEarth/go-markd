package cmkinlinenodes

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_Names(t *testing.T) {
	name, ok := Names()[CodeSpan]
	assert.True(t, ok)
	assert.Equal(t, "CodeSpan", name)

	name, ok = Names()[Emphasis]
	assert.True(t, ok)
	assert.Equal(t, "Emphasis", name)

	name, ok = Names()[Strong]
	assert.True(t, ok)
	assert.Equal(t, "Strong", name)

	name, ok = Names()[Link]
	assert.True(t, ok)
	assert.Equal(t, "Link", name)

	name, ok = Names()[Image]
	assert.True(t, ok)
	assert.Equal(t, "Image", name)

	name, ok = Names()[RawHTML]
	assert.True(t, ok)
	assert.Equal(t, "RawHTML", name)

	name, ok = Names()[HardLineBreak]
	assert.True(t, ok)
	assert.Equal(t, "HardLineBreak", name)

	name, ok = Names()[SoftLineBreak]
	assert.True(t, ok)
	assert.Equal(t, "SoftLineBreak", name)

	var code ast.NodeCode = 9999
	name, ok = Names()[code]
	assert.False(t, ok)
	assert.Equal(t, "", name)
}
