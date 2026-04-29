package blocknodes

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"

	"github.com/stretchr/testify/assert"
)

func Test_Names(t *testing.T) {
	name, ok := Names()[Document]
	assert.True(t, ok)
	assert.Equal(t, "Document", name)

	name, ok = Names()[Paragraph]
	assert.True(t, ok)
	assert.Equal(t, "Paragraph", name)

	name, ok = Names()[IndentedCode]
	assert.True(t, ok)
	assert.Equal(t, "IndentedCode", name)

	var code ast.NodeCode = 9999
	name, ok = Names()[code]
	assert.False(t, ok)
	assert.Equal(t, "", name)
}
