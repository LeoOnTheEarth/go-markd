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

func Test_CodeSpanParser_Parse(t *testing.T) {
	cases := []struct {
		content     string
		code        ast.NodeCode
		text        string
		cursorIndex int
	}{
		{"`foo`", cmkinlinenodes.CodeSpan, "foo", 5},
		{"` foo `", cmkinlinenodes.CodeSpan, "foo", 7},
		{"``foo``", cmkinlinenodes.CodeSpan, "foo", 7},
		{"`foo` bar", cmkinlinenodes.CodeSpan, "foo", 4},
		{"` foo ` bar", cmkinlinenodes.CodeSpan, "foo", 6},
		{"``foo`` bar", cmkinlinenodes.CodeSpan, "foo", 6},
		{"`foo``", inlinenodes.Text, "`", 0},
		{"``foo`", inlinenodes.Text, "``", 1},
		{"``foo", inlinenodes.Text, "``", 1},
		{"`", inlinenodes.Text, "`", 0},
		{"``", inlinenodes.Text, "``", 1},
	}
	parser := NewCodeSpanParser()

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		cursor := common.NewCursor(c.content)
		ctx := inlineparsers.NewContext(nil, common.NewLinkReferenceDefinitionMap())
		node := parser.Parse(cursor, ctx)

		assert.Equal(t, c.code, node.Code, message)
		assert.Equal(t, c.text, node.Text, message)
		assert.Equal(t, c.cursorIndex, cursor.Index(), message)
	}
}
