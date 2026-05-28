package cmkinlineparsers

import (
	"fmt"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"

	"github.com/stretchr/testify/assert"
)

func Test_HardLineBreakParser_Parse(t *testing.T) {
	cases := []struct {
		content     string
		isNil       bool
		code        ast.NodeCode
		text        string
		cursorIndex int
	}{
		{" \nfoo", false, cmkinlinenodes.SoftLineBreak, "", 1},
		{"  \nfoo", false, cmkinlinenodes.HardLineBreak, "", 2},
		{"   \nfoo", false, cmkinlinenodes.HardLineBreak, "", 3},
		{"   \n", false, inlinenodes.Text, "", 3},
		{"  foo", false, inlinenodes.Text, "  ", 1},
		{"   foo", false, inlinenodes.Text, "   ", 2},
		{"   ", false, inlinenodes.Text, "", 2},
		{" foo", true, 0, "", 0},
	}
	parser := NewHardLineBreakParser()

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		ctx := inlineparsers.NewContext(nil, nil)
		cursor := common.NewCursor(c.content)
		node := parser.Parse(cursor, ctx)

		if c.isNil {
			assert.Nil(t, node, message)
		} else if node == nil {
			assert.NotNil(t, node, message)
		} else {
			assert.Equal(t, c.code, node.Code, message)
			assert.Equal(t, c.text, node.Text, message)
			assert.Equal(t, c.cursorIndex, cursor.Index(), message)
		}
	}
}
