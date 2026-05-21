package inlineparsers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"

	"github.com/stretchr/testify/assert"
)

func Test_TestMainInlineParser_Parse(t *testing.T) {
	mainInlineParser := &TestMainInlineParser{}
	parentNode := blocknodes.NewParagraphNode()

	mainInlineParser.Parse("FooBar", parentNode)

	assert.Equal(t, "FooBar", parentNode.FirstChild.Text)
}
