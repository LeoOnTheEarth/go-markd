package blockparsers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"

	"github.com/stretchr/testify/assert"
)

func Test_DocumentContinueParser_Properties(t *testing.T) {
	parser := NewDocumentContinueParser()

	assert.Equal(t, blocknodes.Document, parser.Node().Code)
	assert.True(t, parser.IsContainer())
	assert.False(t, parser.CanAddLazyContinuationLine())
	assert.False(t, parser.ShouldParseInlineNodes())
	assert.True(t, parser.CanAddNode(nil))

	parser.AddLine("")           // for coverage
	parser.ParseInlineNodes(nil) // for coverage
}

func Test_DocumentContinueParser_Continue(t *testing.T) {
	parser := NewDocumentContinueParser()
	ctx := NewContext(NewContinueParserList(NewDocumentContinueParser()))
	cursor := ctx.SetCursor("line1", 1)

	assert.Equal(t, Continue, parser.Continue(cursor, ctx))
}

func Test_DocumentContinueParser_Close(t *testing.T) {
	parser := NewDocumentContinueParser()
	ctx := NewContext(NewContinueParserList(parser))
	ctx.SetCursor("line1", 1)

	assert.Equal(t, 1, parser.Node().StartLineNumber)
	assert.Equal(t, 1, parser.Node().EndLineNumber)

	parser.Close(ctx)

	assert.Equal(t, 1, parser.Node().StartLineNumber)
	assert.Equal(t, 1, parser.Node().EndLineNumber)

	childNode := blocknodes.NewParagraphNode()
	childNode.SetLineNumber(1)
	childNode.SetLineNumber(3)
	parser.Node().AddChild(childNode)

	parser.Close(ctx)

	assert.Equal(t, 1, parser.Node().StartLineNumber)
	assert.Equal(t, 3, parser.Node().EndLineNumber)
}

func Test_DefaultDocumentContinueParserMaker_New(t *testing.T) {
	maker := &DefaultDocumentContinueParserMaker{}
	parser := maker.New()

	assert.IsType(t, &DocumentContinueParser{}, parser)
}
