package cmkinlineparsers

import (
	"fmt"
	"strings"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"

	"github.com/stretchr/testify/assert"
)

func Test_AutoLinkParser_Parse(t *testing.T) {
	cases := []struct {
		content     string
		isNil       bool
		text        string
		destination string
		cursorIndex int
	}{
		{"<https://example.com>", false, "https://example.com", "https://example.com", 20},
		{"<https://example.com> foo", false, "https://example.com", "https://example.com", 20},
		{"<foo123:bar.com>", false, "foo123:bar.com", "foo123:bar.com", 15},
		{"<foo123:bar.com> bar", false, "foo123:bar.com", "foo123:bar.com", 15},
		{"<foo@bar.com>", false, "foo@bar.com", "mailto:foo@bar.com", 12},
		{"<foo@bar.com> foo", false, "foo@bar.com", "mailto:foo@bar.com", 12},
		{"", true, "", "", 0},
		{"<>", true, "", "", 0},
		{"<localhost>", true, "", "", 0},
		{"<https=://example.com>", true, "", "", 0},
		{"<https!://example.com>", true, "", "", 0},
		{"<https://example .com>", true, "", "", 0},
		{"<https://example<.com>", true, "", "", 0},
		{"<foo@=ar.com>", true, "", "", 0},
		{"<foo@=ar.com>", true, "", "", 0},
	}
	parser := NewAutoLinkParser()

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
			assert.Equal(t, inlinenodes.Text, node.FirstChild.Code, message)
			assert.Equal(t, c.text, node.FirstChild.Text, message)
			assert.Equal(t, c.destination, node.Data.(*cmkinlinenodes.LinkData).Destination, message)
			assert.Equal(t, "", node.Data.(*cmkinlinenodes.LinkData).Title, message)
			assert.Equal(t, c.cursorIndex, cursor.Index())
		}
	}
}

func Test_AutoLinkParser_isEmail(t *testing.T) {
	cases := []struct {
		text   string
		result bool
	}{
		{"foo@bar.example.com", true},
		{"foo+special@Bar.baz-bar0.com", true},
		{"foo@b1.example.com", true},
		{"foo@b-1.example.com", true},
		{"foo@b", true},
		{`foo@=ar.example.com`, false},
		{`foo@bar=example.com`, false},
		{`foo@bar.example.com.`, false},
		{`foo@bar.example.com=`, false},
		{`foo@0123456789-123456789-123456789-123456789-123456789-123456789-123.example.com`, false},
		{`foo\+@bar.example.com`, false},
	}
	parser := NewAutoLinkParser()

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.text)
		assert.Equal(t, c.result, parser.isEmail(c.text, strings.IndexRune(c.text, '@')), message)
	}
}
