package cmkinlineparsers

import (
	"fmt"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkdelimiters"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"

	"github.com/stretchr/testify/assert"
)

func Test_EmphasisParser_Parse(t *testing.T) {
	cases := []struct {
		content                                                         string
		advance                                                         int
		noDelimiter, canOpen, canClose, isLeftFlanking, isRightFlanking bool
		previousChar, nextChar                                          rune
		charIndex                                                       int
		text                                                            string
		cursorIndex                                                     int
	}{
		{"foo ***bar", 4, false, true, false, true, false, ' ', 'b', 4, "***", 6},
		{"foo ***'bar'", 4, false, true, false, true, false, ' ', '\'', 4, "***", 6},
		{"foo __bar", 4, false, true, false, true, false, ' ', 'b', 4, "__", 5},
		{"foo*** bar", 3, false, false, true, false, true, 'o', ' ', 3, "***", 5},
		{"'foo'*** bar", 5, false, false, true, false, true, '\'', ' ', 5, "***", 7},
		{"foo__ bar", 3, false, false, true, false, true, 'o', ' ', 3, "__", 4},
		{"foo***bar", 3, false, true, true, true, true, 'o', 'b', 3, "***", 5},
		{"'foo'***'bar'", 5, false, true, true, true, true, '\'', '\'', 5, "***", 7},
		{"foo *** bar", 4, true, false, false, false, false, ' ', ' ', 4, "***", 6},
	}
	parser := NewEmphasisParser()

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		ctx := inlineparsers.NewContext(nil, nil)
		cursor := common.NewCursor(c.content)
		cursor.Advance(c.advance)
		node := parser.Parse(cursor, ctx)
		delimiter := ctx.DelimiterStack().Top

		assert.Equal(t, inlinenodes.Text, node.Code, message)
		assert.Equal(t, c.text, node.Text, message)
		assert.Equal(t, c.cursorIndex, cursor.Index(), message)

		if c.noDelimiter {
			assert.Nil(t, delimiter, message)
		} else if delimiter == nil {
			assert.NotNil(t, delimiter, message)
		} else {
			assert.Equal(t, cmkdelimiters.Emphasis, delimiter.Code, message)
			assert.Equal(t, c.canOpen, delimiter.CanOpen, message)
			assert.Equal(t, c.canClose, delimiter.CanClose, message)
			assert.Equal(t, c.isLeftFlanking, delimiter.IsLeftFlanking, message)
			assert.Equal(t, c.isRightFlanking, delimiter.IsRightFlanking, message)
			assert.Equal(t, c.previousChar, delimiter.PreviousChar, message)
			assert.Equal(t, c.nextChar, delimiter.NextChar, message)
			assert.Equal(t, c.charIndex, delimiter.CharIndex, message)
		}
	}
}
