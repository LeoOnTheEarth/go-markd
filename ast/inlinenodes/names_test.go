package inlinenodes

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_Names(t *testing.T) {
	name, ok := Names()[Text]
	assert.True(t, ok)
	assert.Equal(t, "Text", name)

	var code ast.NodeCode = 9999
	name, ok = Names()[code]
	assert.False(t, ok)
	assert.Equal(t, "", name)
}
