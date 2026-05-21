package blockparsers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/common"

	"github.com/stretchr/testify/assert"
)

func Test_NewContext(t *testing.T) {
	continueParserList := NewContinueParserList(NewDocumentContinueParser())
	ctx := NewContext(continueParserList)

	assert.Nil(t, ctx.Cursor())
	assert.IsType(t, &common.LinkReferenceDefinitionMap{}, ctx.LinkReferenceDefinitionMap())
	assert.IsType(t, &ContinueParserList{}, ctx.ContinueParserList())
}

func Test_Context_SetCursor(t *testing.T) {
	ctx := NewContext(NewContinueParserList(NewDocumentContinueParser()))

	ctx.SetCursor("line1", 1)
	assert.Equal(t, "line1", ctx.Cursor().Tail())

	ctx.SetCursor("line2", 2)
	assert.Equal(t, "line2", ctx.Cursor().Tail())
}
