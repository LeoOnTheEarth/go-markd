package cmkinlineparsers

import (
	"fmt"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"

	"github.com/stretchr/testify/assert"
)

func Test_HtmlEntityParser_Parse(t *testing.T) {
	cases := []struct {
		content     string
		isNil       bool
		text        string
		cursorIndex int
	}{
		{"&amp;foo", false, "&", 4},
		{"&am p;foo", true, "", 0},
		{"&am\tp;foo", true, "", 0},
		{"&am\np;foo", true, "", 0},
		{"&amp", true, "", 0},
		{"&amx;foo", true, "", 0},
	}
	parser := NewHtmlEntityParser()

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
			assert.Equal(t, inlinenodes.Text, node.Code, message)
			assert.Equal(t, c.text, node.Text, message)
			assert.Equal(t, c.cursorIndex, cursor.Index(), message)
		}
	}
}
