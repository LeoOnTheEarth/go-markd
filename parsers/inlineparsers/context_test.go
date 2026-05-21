package inlineparsers

import (
	"strings"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/common"

	"github.com/stretchr/testify/assert"
)

func Test_NewContext(t *testing.T) {
	parentNode := blocknodes.NewParagraphNode()
	linkMap := common.NewLinkReferenceDefinitionMap()
	ctx := NewContext(parentNode, linkMap)

	assert.IsType(t, &ast.DelimiterStack{}, ctx.DelimiterStack())
	assert.Equal(t, parentNode, ctx.ParentNode())
	assert.Equal(t, linkMap, ctx.LinkReferenceDefinitionMap())
	assert.IsType(t, &strings.Builder{}, ctx.PlainText())
}
