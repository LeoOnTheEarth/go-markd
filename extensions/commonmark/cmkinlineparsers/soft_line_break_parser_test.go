package cmkinlineparsers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"

	"github.com/stretchr/testify/assert"
)

func Test_SoftLineBreakParser_Parse(t *testing.T) {
	parser := NewSoftLineBreakParser()
	ctx := inlineparsers.NewContext(nil, nil)
	cursor := common.NewCursor("\nfoo")
	node := parser.Parse(cursor, ctx)

	if node == nil {
		assert.NotNil(t, node)
	} else {
		assert.Equal(t, cmkinlinenodes.SoftLineBreak, node.Code)
		assert.Equal(t, "", node.Text)
		assert.Equal(t, 0, cursor.Index())
	}
}
