package cmkdelimiters

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_Names(t *testing.T) {
	name, ok := Names()[Emphasis]
	assert.True(t, ok)
	assert.Equal(t, "Emphasis", name)

	name, ok = Names()[LinkOpener]
	assert.True(t, ok)
	assert.Equal(t, "LinkOpener", name)

	name, ok = Names()[ImageOpener]
	assert.True(t, ok)
	assert.Equal(t, "ImageOpener", name)

	var code ast.NodeCode = 9999
	name, ok = Names()[code]
	assert.False(t, ok)
	assert.Equal(t, "", name)
}
