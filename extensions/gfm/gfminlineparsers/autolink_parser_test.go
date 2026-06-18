package gfminlineparsers

import (
	"fmt"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"

	"github.com/stretchr/testify/assert"
)

func Test_AutoLinkParser_Parse_Link(t *testing.T) {
	parser := NewAutoLinkParser()
	cases := []struct {
		content      string
		advance      int
		isNil        bool
		text         string
		destination  string
		cursorIndex  int
		ctxPlainText string
	}{
		{"www.example.com", 0, false, "www.example.com", "https://www.example.com", 14, ""},
		{`"www.example.com"`, 1, false, "www.example.com", "https://www.example.com", 15, ""},
		{"www.example.com.", 0, false, "www.example.com", "https://www.example.com", 14, ""},
		{"www.example.com/abc ", 0, false, "www.example.com/abc", "https://www.example.com/abc", 18, ""},
		{"www.example.com/abc<", 0, false, "www.example.com/abc", "https://www.example.com/abc", 18, ""},
		{"www.foo.bar/abc=((123))", 0, false, "www.foo.bar/abc=((123))", "https://www.foo.bar/abc=((123))", 22, ""},
		{"www.foo.bar/abc=((123))))", 0, false, "www.foo.bar/abc=((123))", "https://www.foo.bar/abc=((123))", 22, ""},
		{"www.example.com/foo?bar=123&amp;", 0, false, "www.example.com/foo?bar=123", "https://www.example.com/foo?bar=123", 26, ""},
		{"www.example.com/foo?bar=123&amp=;", 0, false, "www.example.com/foo?bar=123&amp=", "https://www.example.com/foo?bar=123&amp=", 31, ""},
		{"www.", 0, true, "", "", 3, "www."},
		{"www.foo_.bar", 0, true, "", "", 3, "www."},
		{"xwww.foo.bar", 0, true, "", "", 0, ""},
		{"ww.foo_.bar", 0, true, "", "", 0, ""},
		{"https://www.example.com", 0, false, "https://www.example.com", "https://www.example.com", 22, ""},
		{`"https://www.example.com"`, 1, false, "https://www.example.com", "https://www.example.com", 23, ""},
		{"https://www.example.com.", 0, false, "https://www.example.com", "https://www.example.com", 22, ""},
		{"https://www.example.com/abc ", 0, false, "https://www.example.com/abc", "https://www.example.com/abc", 26, ""},
		{"https://www.example.com/abc<", 0, false, "https://www.example.com/abc", "https://www.example.com/abc", 26, ""},
		{"https://www.", 0, false, "https://www", "https://www", 10, ""},
		{"http://www.example.com", 0, false, "http://www.example.com", "http://www.example.com", 21, ""},
		{`"http://www.example.com"`, 1, false, "http://www.example.com", "http://www.example.com", 22, ""},
		{"http://www.example.com.", 0, false, "http://www.example.com", "http://www.example.com", 21, ""},
		{"http://www.", 0, false, "http://www", "http://www", 9, ""},
		{"https://www.foo.bar/abc=((123))", 0, false, "https://www.foo.bar/abc=((123))", "https://www.foo.bar/abc=((123))", 30, ""},
		{"https://www.foo.bar/abc=((123))))", 0, false, "https://www.foo.bar/abc=((123))", "https://www.foo.bar/abc=((123))", 30, ""},
		{"https://www.example.com/foo?bar=123&amp;", 0, false, "https://www.example.com/foo?bar=123", "https://www.example.com/foo?bar=123", 34, ""},
		{"https://www.example.com/foo?bar=123&amp=;", 0, false, "https://www.example.com/foo?bar=123&amp=", "https://www.example.com/foo?bar=123&amp=", 39, ""},
		{"http:/www.", 0, true, "", "", 0, ""},
		{"https://www.foo_.bar", 0, true, "", "", 7, "https://"},
		{"http://www.foo_.bar", 0, true, "", "", 6, "http://"},
		{"http", 0, true, "", "", 0, ""},
		{"http:/", 0, true, "", "", 0, ""},
		{"https:/", 0, true, "", "", 0, ""},
		{"http1234", 0, true, "", "", 0, ""},
		{"xhttp://www.foo.bar", 0, true, "", "", 0, ""},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		cursor := common.NewCursor(c.content)
		parent := blocknodes.NewParagraphNode()
		ctx := inlineparsers.NewContext(parent, common.NewLinkReferenceDefinitionMap())

		cursor.Advance(c.advance)

		node := parser.Parse(cursor, ctx)

		if c.isNil {
			assert.Nil(t, node, message)
		} else if node == nil {
			assert.NotNil(t, node, message)
		} else {
			data := node.Data.(*cmkinlinenodes.LinkData)
			text := node.FirstChild.Text

			assert.Equal(t, cmkinlinenodes.Link, node.Code, message)
			assert.Equal(t, c.text, text, message)
			assert.Equal(t, c.destination, data.Destination, message)
			assert.Equal(t, "", data.Title, message)
		}
		assert.Equal(t, c.cursorIndex, cursor.Index(), message)
		assert.Equal(t, c.ctxPlainText, ctx.PlainText().String(), message)
	}
}

func Test_AutoLinkParser_Parse_EmailLinkWithoutProtocol(t *testing.T) {
	parser := NewAutoLinkParser()
	cases := []struct {
		localParts       []string
		content          string
		advance          int
		isNil            bool
		destination      string
		cursorIndex      int
		previousNodeText string
		childNodeTexts   []string
	}{
		{[]string{"foo"}, "foo@example.com", 3, false, "mailto:foo@example.com", 14, "", []string{"foo", "@example.com"}},
		{[]string{"foo"}, "foo@example.com.", 3, false, "mailto:foo@example.com", 14, "", []string{"foo", "@example.com"}},
		{[]string{"`foo", ":bar"}, "`foo`:bar@example.com.", 9, false, "mailto:bar@example.com", 20, ":", []string{"bar", "@example.com"}},
		{[]string{"foo", "_", "bar"}, "foo_bar@example.com", 7, false, "mailto:foo_bar@example.com", 18, "", []string{"foo", "_", "bar", "@example.com"}},
		{[]string{"_", "bar"}, "_bar@example.com", 4, false, "mailto:_bar@example.com", 15, "", []string{"_", "bar", "@example.com"}},
		{[]string{"abc!foo", "_", "bar"}, "abc!foo_bar@example.com", 11, false, "mailto:foo_bar@example.com", 22, "abc!", []string{"foo", "_", "bar", "@example.com"}},
		{[]string{"_", "bar"}, "_bar@example.com_", 4, false, "mailto:bar@example.com", 15, "", []string{"bar", "@example.com"}},
		{[]string{"___", "bar"}, "___bar@example.com_", 6, false, "mailto:bar@example.com", 17, "", []string{"bar", "@example.com"}},
		{[]string{""}, "@example.com", 0, true, "", 0, "", []string{}},
		{[]string{"foo"}, "foo@example", 3, true, "", 3, "", []string{}},
		{[]string{"foo"}, "foo@example..com", 3, true, "", 3, "", []string{}},
		{[]string{"`foo"}, "`foo`@example.com", 5, true, "", 5, "", []string{}},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		cursor := common.NewCursor(c.content)
		parent := testBuildParentNodes(c.localParts)
		ctx := inlineparsers.NewContext(parent, common.NewLinkReferenceDefinitionMap())

		cursor.Advance(c.advance)

		node := parser.Parse(cursor, ctx)

		if c.isNil {
			assert.Nil(t, node, message)
		} else if node == nil {
			assert.NotNil(t, node, message)
		} else {
			data := node.Data.(*cmkinlinenodes.LinkData)

			assert.Equal(t, cmkinlinenodes.Link, node.Code, message)
			assert.Equal(t, c.destination, data.Destination, message)
			assert.Equal(t, "", data.Title, message)

			i := 0
			for n := node.FirstChild; n != nil && i < len(c.childNodeTexts); n = n.Next {
				assert.Equal(t, c.childNodeTexts[i], n.Text, message)
				i++
			}
			assert.Equal(t, len(c.childNodeTexts), i, message)

			if c.previousNodeText != "" {
				assert.NotNil(t, parent.LastChild, message)
				assert.Equal(t, c.previousNodeText, parent.LastChild.Text, message)
			}
		}
		assert.Equal(t, c.cursorIndex, cursor.Index(), message)
	}
}

func Test_AutoLinkParser_Parse_EmailLinkWithProtocol(t *testing.T) {
	parser := NewAutoLinkParser()
	cases := []struct {
		content     string
		startIndex  int
		isNil       bool
		destination string
		cursorIndex int
	}{
		{"mailto:foo@example.com", 0, false, "mailto:foo@example.com", 21},
		{"xmpp:foo@example.com", 0, false, "xmpp:foo@example.com", 19},
		{"mailto:foo@example.com.", 0, false, "mailto:foo@example.com", 21},
		{"xmpp:foo@example.com.", 0, false, "xmpp:foo@example.com", 19},
		{"mailto:@example.com.", 0, false, "mailto:@example.com", 18},
		{"xmpp:@example.com.", 0, false, "xmpp:@example.com", 16},
		{"_mailto:foo@example.com_", 1, false, "mailto:foo@example.com", 22},
		{"_xmpp:foo@example.com_", 1, false, "xmpp:foo@example.com", 20},
		{"xmpp:foo@example.com/bar", 0, false, "xmpp:foo@example.com/bar", 23},
		{"xmpp:foo@example.com/bar.com", 0, false, "xmpp:foo@example.com/bar.com", 27},
		{"xmpp:foo@example.com/bar.com@res", 0, false, "xmpp:foo@example.com/bar.com@res", 31},
		{"xmpp:foo@example.com/bar.com@res!", 0, false, "xmpp:foo@example.com/bar.com@res", 31},
		{"xmpp:foo@example.com/bar.com/res", 0, false, "xmpp:foo@example.com/bar.com", 27},
		{"mailt:@example.com.", 0, true, "", 0},
		{"xmp:@example.com.", 0, true, "", 0},
		{"mailto:foo.example.com.", 0, true, "", 0},
		{"xmpp:foo.example.com.", 0, true, "", 0},
		{"mailto:foo@example.com_", 0, true, "", 0},
		{"xmpp:foo@example.com_", 0, true, "", 0},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		cursor := common.NewCursor(c.content)
		parent := blocknodes.NewParagraphNode()
		ctx := inlineparsers.NewContext(parent, common.NewLinkReferenceDefinitionMap())

		cursor.AdvanceTo(c.startIndex)

		if c.startIndex > 0 {
			parent.AddChild(inlinenodes.NewTextNode(c.content[:c.startIndex]))
		}

		node := parser.Parse(cursor, ctx)

		if c.isNil {
			assert.Nil(t, node, message)
		} else if node == nil {
			assert.NotNil(t, node, message)
		} else {
			data := node.Data.(*cmkinlinenodes.LinkData)

			assert.Equal(t, cmkinlinenodes.Link, node.Code, message)
			assert.Equal(t, c.destination, node.FirstChild.Text, message)
			assert.Equal(t, c.destination, data.Destination, message)
			assert.Equal(t, "", data.Title, message)
		}
		assert.Equal(t, c.cursorIndex, cursor.Index(), message)
	}
}

func Test_AutoLinkParser_parseLink(t *testing.T) {
	parser := NewAutoLinkParser()
	cases := []struct {
		content    string
		startIndex int
		ok         bool
		endIndex   int
	}{
		{"www.example.com", 0, true, 14},
		{"www.example.com/foo", 0, true, 18},
		{"www.example.com/foo?bar=123 foobar", 0, true, 26},
		{"www.example.com/foo?bar=123<foobar", 0, true, 26},
		{"www.example.com/foo?bar=((123))", 0, true, 30},
		{"www.example.com/foo?bar=((123))))", 0, true, 30},
		{"www.example.com/foo?bar=123&amp;", 0, true, 26},
		{"www.example.com/foo?bar=123&amp=;", 0, true, 31},
		{"www.foo_bar.com/foo?bar=123", 0, false, 0},
		{"http://www.example.com/foo?bar=123 foobar", 7, true, 26},
		{"https://www.example.com/foo?bar=123 foobar", 8, true, 26},
		{"https://www.example.com/foo?bar=((123))", 8, true, 30},
		{"https://www.example.com/foo?bar=((123))))", 8, true, 30},
		{"https://www.example.com/foo?bar=123&amp;", 8, true, 26},
		{"https://www.example.com/foo?bar=123&amp=;", 8, true, 31},
		{"https://www.foo_bar.com/foo?bar=123 foobar", 8, false, 0},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		ok, endIndex := parser.parseLink(c.content[c.startIndex:])

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_AutoLinkParser_validateDomain(t *testing.T) {
	parser := NewAutoLinkParser()
	cases := []struct {
		content  string
		ok       bool
		endIndex int
	}{
		{"www.example.com", true, 15},
		{"www.example", true, 11},
		{"www.", true, 4},
		{"www.foo_bar.foo.bar", true, 19},
		{"www.example.com/foo", true, 15},
		{"www.example.com/", true, 15},
		{"www.example.com#foo", true, 15},
		{"www.example.com#", true, 15},
		{"www.example.com?foo=bar", true, 15},
		{"www.example.com?", true, 15},
		{"www.example.com&foo=bar", true, 15},
		{"www.example.com&", true, 15},
		{"www.example.com.", true, 16},
		{"www", false, 0},
		{"www.foo_.bar", false, 0},
		{"www.foo._bar", false, 0},
		{"www.foo_._bar", false, 0},
		{"www._foo", false, 0},
		{"www_.foo", false, 0},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		ok, endIndex := parser.validateDomain(c.content)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_AutoLinkParser_validatePath(t *testing.T) {
	parser := NewAutoLinkParser()
	cases := []struct {
		content    string
		startIndex int
		endIndex   int
	}{
		{"www.example.com?foo=bar? ", 15, 22},
		{"www.example.com?foo=bar?<", 15, 22},
		{"www.example.com?foo=bar! ", 15, 22},
		{"www.example.com?foo=bar. ", 15, 22},
		{"www.example.com?foo=bar, ", 15, 22},
		{"www.example.com?foo=bar: ", 15, 22},
		{"www.example.com?foo=bar* ", 15, 22},
		{"www.example.com?foo=bar_ ", 15, 22},
		{"www.example.com?foo=bar~ ", 15, 22},
		{"www.example.com?foo=bar' ", 15, 22},
		{`www.example.com?foo=bar" `, 15, 22},
		{`www.example.com?foo=bar?!.,:*_~'" `, 15, 22},
		{"www.example.com?foo=(bar) ", 15, 24},
		{"www.example.com?foo=(bar)<", 15, 24},
		{"www.example.com?foo=((bar)) ", 15, 26},
		{"www.example.com?foo=(bar))) ", 15, 24},
		{"www.example.com?foo=(bar)))) ", 15, 24},
		{"www.example.com?foo=((bar)))) ", 15, 26},
		{"www.example.com?foo=abc&amp; ", 15, 22},
		{"www.example.com?foo=abc&abc123; ", 15, 22},
		{"www.example.com?foo=abc&123; ", 15, 22},
		{"www.example.com?foo=abc&abc=123; ", 15, 30},
		{"www.example.com", 15, 14},
		{"www.example.com ", 15, 14},
		{"www.example.com<", 15, 14},
		{"www.example.com.", 16, 14},
		{`"www.example.com"`, 16, 15},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		endIndex := parser.validatePath(c.content, c.startIndex)

		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_AutoLinkParser_validateEntity(t *testing.T) {
	parser := NewAutoLinkParser()
	cases := []struct {
		content string
		ok      bool
	}{
		{"&amp;", true},
		{"&a1b2c3;", true},
		{"&a!bc;", false},
		{"&ab+c;", false},
		{"&;", false},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		ok := parser.validateEntity(c.content[1 : len(c.content)-1])

		assert.Equal(t, c.ok, ok, message)
	}
}

func Test_AutoLinkParser_parseEmailLinkWithoutProtocol(t *testing.T) {
	parser := NewAutoLinkParser()
	cases := []struct {
		localParts        []string
		content           string
		ok                bool
		endIndex          int
		localPartText     string
		localPartEndIndex int
	}{
		{[]string{""}, "@example.com", false, 0, "", 0},
		{[]string{"`foo"}, "@example.com", false, 0, "", 0},
		{[]string{"`foo", ""}, "@example.com", false, 0, "", 0},
		{[]string{"", ""}, "@example.com", false, 0, "", 0},
		{[]string{"foo"}, "@example.com", true, 11, "foo", 0},
		{[]string{"foo"}, "@example.com.", true, 11, "foo", 0},
		{[]string{"foo", "_", "bar"}, "@example.com", true, 11, "foo_bar", 0},
		{[]string{"abc!", "foo"}, "@example.com", true, 11, "foo", 0},
		{[]string{"abc!foo", "_", "bar"}, "@example.com", true, 11, "foo_bar", 4},
		{[]string{"abc!", ""}, "@example.com", false, 0, "", 0},
		{[]string{"___", "foo"}, "@example.com", true, 11, "___foo", 0},
		{[]string{"!___", "foo"}, "@example.com", true, 11, "___foo", 1},
		{[]string{"!___", "foo"}, "@example.com_", true, 11, "foo", 0},
		{[]string{"___", "foo"}, "@example.com_", true, 11, "foo", 0},
		{[]string{"___"}, "@example.com", true, 11, "___", 0},
		{[]string{"___"}, "@example.com_", false, 0, "", 0},
		{[]string{"foo"}, "@example.com_", false, 0, "", 0},
		{[]string{"___!", "foo"}, "@example.com_", false, 0, "", 0},
		{[]string{" ", "_", "foo"}, "@example.com_", true, 11, "foo", 0},
		{[]string{"foo"}, "@", false, 0, "", 0},
		{[]string{"foo"}, "@example", false, 0, "", 0},
		{[]string{"foo"}, "@example.", false, 0, "", 0},
		{[]string{"foo"}, "@example..com", false, 0, "", 0},
		{[]string{"foo"}, "@example.=com", false, 0, "", 0},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %v %q", index, c.localParts, c.content)
		parent := testBuildParentNodes(c.localParts)
		ok, endIndex, local := parser.parseEmailLinkWithoutProtocol(c.content, parent.LastChild)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.endIndex, endIndex, message)

		if c.localPartText == "" {
			assert.Nil(t, local, message)
		} else if local == nil {
			assert.NotNil(t, local, message)
		} else {
			assert.Equal(t, c.localPartText, local.string(), message)
			assert.Equal(t, c.localPartEndIndex, local.endIndex, message)
		}
	}
}

func Test_AutoLinkParser_parseEmailLinkWithProtocol(t *testing.T) {
	parser := NewAutoLinkParser()
	cases := []struct {
		content        string
		startIndex     int
		parentLastNode *ast.Node
		protocol       int
		ok             bool
		endIndex       int
	}{
		{"mailto:foo@bar.com", 6, nil, emailProtocolMailto, true, 17},
		{"xmpp:foo@bar.com", 4, nil, emailProtocolXmpp, true, 15},
		{"mailto:foo@bar.com.", 6, nil, emailProtocolMailto, true, 17},
		{"xmpp:foo@bar.com.", 4, nil, emailProtocolXmpp, true, 15},
		{`"mailto:foo@bar.com"`, 7, nil, emailProtocolMailto, true, 18},
		{`"xmpp:foo@bar.com"`, 5, nil, emailProtocolXmpp, true, 16},
		{"mailto:@bar.com", 6, nil, emailProtocolMailto, true, 14},
		{"xmpp:@bar.com", 4, nil, emailProtocolXmpp, true, 12},
		{"xmpp:foo@bar.com/baz", 4, nil, emailProtocolXmpp, true, 19},
		{"xmpp:foo@bar.com/baz@resource", 4, nil, emailProtocolXmpp, true, 28},
		{"xmpp:foo@bar.com/baz.net@resource", 4, nil, emailProtocolXmpp, true, 32},
		{"xmpp:foo@bar.com/baz=net@resource", 4, nil, emailProtocolXmpp, true, 19},
		{"xmpp:foo@bar.com/baz.net=resource", 4, nil, emailProtocolXmpp, true, 23},
		{"xmpp:foo@bar.com/baz.net@resource=", 4, nil, emailProtocolXmpp, true, 32},
		{"xmpp:foo@bar.com/baz.net/resource", 4, nil, emailProtocolXmpp, true, 23},
		{"mailto:bar.com", 6, nil, emailProtocolMailto, false, 0},
		{"xmpp:bar.com", 4, nil, emailProtocolXmpp, false, 0},
		{"mailto:foo@foo=bar.com", 6, nil, emailProtocolMailto, false, 0},
		{"xmpp:foo@bar=123.com", 4, nil, emailProtocolXmpp, false, 0},
		{"mailto:foo@bar", 6, nil, emailProtocolMailto, false, 0},
		{"xmpp:foo@bar", 4, nil, emailProtocolXmpp, false, 0},
		{"mailto:foo@bar.", 6, nil, emailProtocolMailto, false, 0},
		{"xmpp:foo@bar.", 4, nil, emailProtocolXmpp, false, 0},
		{"mailto:foo@bar.com- abc", 6, nil, emailProtocolMailto, false, 0},
		{"xmpp:foo@bar.com- abc", 4, nil, emailProtocolXmpp, false, 0},
		{"mailto:foo@bar.com_ abc", 6, nil, emailProtocolMailto, false, 0},
		{"xmpp:foo@bar.com_ abc", 4, nil, emailProtocolXmpp, false, 0},
		{"xmpp:foo@bar.com/baz_ abc", 4, nil, emailProtocolXmpp, false, 0},
		{"xmpp:foo@bar.com/", 4, nil, emailProtocolXmpp, false, 0},
		{"xmpp:foo@bar.com_", 4, inlinenodes.NewTextNode("_"), emailProtocolXmpp, true, 15},
		{"xmpp:foo@bar.com/foo_", 4, inlinenodes.NewTextNode("_"), emailProtocolXmpp, true, 19},
		{"xmpp:foo@bar.com_/foo_", 4, inlinenodes.NewTextNode("_"), emailProtocolXmpp, true, 15},
		{"xmpp:foo@bar.com", 4, cmkinlinenodes.NewCodeSpanNode("_"), emailProtocolXmpp, true, 15},
		{"xmpp:foo@bar.com", 4, inlinenodes.NewTextNode(" "), emailProtocolXmpp, true, 15},
		{"xmpp:foo@bar.com", 4, inlinenodes.NewTextNode(""), emailProtocolXmpp, true, 15},
		{"xmpp:foo@bar.com_", 4, inlinenodes.NewTextNode(" "), emailProtocolXmpp, false, 0},
		{"xmpp:foo@bar.com_", 4, cmkinlinenodes.NewCodeSpanNode("_"), emailProtocolXmpp, false, 0},
		{"xmpp:foo@bar.com_", 4, inlinenodes.NewTextNode("abc"), emailProtocolXmpp, false, 0},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		ok, endIndex := parser.parseEmailLinkWithProtocol(c.content, c.startIndex, c.protocol, c.parentLastNode)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_AutoLinkParser_parseEmailLocalPartWithProtocol(t *testing.T) {
	parser := NewAutoLinkParser()
	cases := []struct {
		content    string
		startIndex int
		ok         bool
		endIndex   int
	}{
		{"xmpp:foo@bar.com", 4, true, 8},
		{"mailto:foo@bar.com", 6, true, 10},
		{"xmpp:@bar.com", 4, true, 5},
		{"mailto:@bar.com", 6, true, 7},
		{"xmpp:foo.bar", 4, false, 0},
		{"xmpp:foo=bar.com", 4, false, 0},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		ok, endIndex := parser.parseEmailLocalPartWithProtocol(c.content, c.startIndex)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_AutoLinkParser_isValidEmailProtocolPrefix(t *testing.T) {
	parser := NewAutoLinkParser()
	cases := []struct {
		content  string
		nodeCode ast.NodeCode
		ok       bool
	}{
		{"abc", cmkinlinenodes.CodeSpan, true},
		{"", inlinenodes.Text, true},
		{"abc!", inlinenodes.Text, true},
		{`abc"`, inlinenodes.Text, true},
		{"abc ", inlinenodes.Text, true},
		{"abc", inlinenodes.Text, false},
		{"123", inlinenodes.Text, false},
		{"abc.", inlinenodes.Text, false},
		{"abc-", inlinenodes.Text, false},
		{"abc_", inlinenodes.Text, true},
		{"abc+", inlinenodes.Text, false},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		node := ast.NewNode(ast.NodeTypeInline, ' ', c.nodeCode)
		node.Text = c.content
		ok := parser.isValidEmailProtocolPrefix(node)

		assert.Equal(t, c.ok, ok, message)
	}
}

func Test_AutoLinkParser_parseEmailDomainPart(t *testing.T) {
	parser := NewAutoLinkParser()
	cases := []struct {
		content              string
		startIndex           int
		excludeEndUnderscore bool
		ok                   bool
		endIndex             int
	}{
		{"foo@bar.example.com", 3, false, true, 18},
		{"foo@example.com", 3, false, true, 14},
		{"foo@bar.example.com.", 3, false, true, 18},
		{"foo@bar.example..com", 3, false, true, 14},
		{"foo@bar.com/res@abc.net", 3, false, true, 10},
		{"foo@bar.example.com-", 3, false, true, 19},
		{"foo@bar.example.com---", 3, false, true, 21},
		{"foo@bar.example.com_", 3, false, true, 19},
		{"foo@bar.example.com___", 3, false, true, 21},
		{"foo@bar.example.com_", 3, true, true, 18},
		{"foo@bar.example.com___", 3, true, true, 18},
		{"foo@bar.example.com", 3, true, true, 18},
		{"foo@bar.example.com._", 3, true, true, 18},
		{"foo@foo-123.bar_223.com", 3, false, true, 22},
		{"foo@foo!123.bar|223.com", 3, false, false, 0},
		{"foo@foo=123.bar~223.com", 3, false, false, 0},
		{"foo@", 3, false, false, 0},
		{"foo@=", 3, false, false, 0},
		{"foo@.", 3, false, false, 0},
		{"foo@bar", 3, false, false, 0},
		{"foo@bar.", 3, false, false, 0},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		ok, endIndex := parser.parseEmailDomainPart(c.content, c.startIndex, c.excludeEndUnderscore)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_AutoLinkParser_parseEmailResourcePart(t *testing.T) {
	parser := NewAutoLinkParser()
	cases := []struct {
		content    string
		startIndex int
		ok         bool
		endIndex   int
	}{
		{"xmpp:foo@bar.com/bar123", 16, true, 22},
		{"xmpp:foo@bar.com/bar123@example", 16, true, 30},
		{"xmpp:foo@bar.com/bar123@example.com", 16, true, 34},
		{"xmpp:foo@bar.com/bar123@example.com!!", 16, true, 34},
		{"xmpp:foo@bar.com/bar123@example.com/foobar", 16, true, 34},
		{"xmpp:foo@bar.com/!res", 16, false, 0},
		{"xmpp:foo@bar.com/", 16, false, 0},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		ok, endIndex := parser.parseEmailResourcePart(c.content, c.startIndex)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_newLocalPart(t *testing.T) {
	cases := []struct {
		nodeTexts    []string
		endNodeIndex int
		endIndex     int
	}{
		{[]string{"foo", "_", "bar"}, 0, 0},
		{[]string{"test!foo", "_", "bar"}, 0, 5},
		{[]string{"test!", "foo", "_", "bar"}, 1, 0},
		{[]string{"test!", "x=foo", "_", "bar"}, 1, 2},
		{[]string{"`foo", "bar"}, 1, 0},
		{[]string{"`foo"}, -1, 0},
		{[]string{}, -1, 0},
		{[]string{"`foo", ""}, -1, 0},
		{[]string{"foo!"}, -1, 0},
		{[]string{""}, -1, 0},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %v", index, c.nodeTexts)
		parent := testBuildParentNodes(c.nodeTexts)
		local := newLocalPart(parent.LastChild)

		if c.endNodeIndex == -1 {
			assert.Nil(t, local, message)
		} else if local == nil {
			assert.NotNil(t, local, message)
		} else {
			endNode := testFindNode(parent, c.endNodeIndex)

			assert.Equal(t, endNode, local.endNode, message)
			assert.Equal(t, c.endIndex, local.endIndex, message)
		}
	}
}

func Test_localPart_trimStartUnderscores(t *testing.T) {
	cases := []struct {
		nodeTexts    []string
		result       bool
		endNodeIndex int
		endIndex     int
	}{
		{[]string{"foo", "_", "bar"}, true, 0, 0},
		{[]string{"`foo", "_", "bar"}, true, 2, 0},
		{[]string{"___", "bar"}, true, 1, 0},
		{[]string{"___"}, false, -1, 0},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %v", index, c.nodeTexts)
		parent := testBuildParentNodes(c.nodeTexts)
		local := newLocalPart(parent.LastChild)
		result := local.trimStartUnderscores()
		endNode := testFindNode(parent, c.endNodeIndex)

		if local == nil {
			assert.NotNil(t, local, message)
		} else {
			assert.Equal(t, c.result, result, message)
			assert.Equal(t, endNode, local.endNode, message)
			assert.Equal(t, c.endIndex, local.endIndex, message)
		}
	}
}

func Test_localPart_canExcludeEndUnderscore(t *testing.T) {
	cases := []struct {
		nodeTexts []string
		result    bool
	}{
		{[]string{"foo", "_", "bar"}, false},
		{[]string{"foo_", "bar"}, false},
		{[]string{"_", "bar"}, true},
		{[]string{"!_", "bar"}, true},
		{[]string{"!", "_bar"}, true},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %v", index, c.nodeTexts)
		parent := testBuildParentNodes(c.nodeTexts)
		local := newLocalPart(parent.LastChild)

		if local == nil {
			assert.NotNil(t, local, message)
		} else {
			assert.Equal(t, c.result, local.canExcludeEndUnderscore, message)
		}
	}
}

func Test_localPart_string(t *testing.T) {
	cases := []struct {
		nodeTexts []string
		trim      bool
		result    string
	}{
		{[]string{"foo", "_", "bar"}, false, "foo_bar"},
		{[]string{"foo_", "bar"}, false, "foo_bar"},
		{[]string{"_", "bar"}, false, "_bar"},
		{[]string{"!_", "bar"}, false, "_bar"},
		{[]string{"!", "_bar"}, false, "_bar"},
		{[]string{"foo", "_", "bar"}, true, "foo_bar"},
		{[]string{"foo_", "bar"}, true, "foo_bar"},
		{[]string{"_", "bar"}, true, "bar"},
		{[]string{"!_", "bar"}, true, "bar"},
		{[]string{"!", "_bar"}, true, "bar"},
		{[]string{"!___", "bar"}, true, "bar"},
		{[]string{"___", "bar"}, true, "bar"},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %v", index, c.nodeTexts)
		parent := testBuildParentNodes(c.nodeTexts)
		local := newLocalPart(parent.LastChild)

		if c.trim {
			local.trimStartUnderscores()
		}

		assert.Equal(t, c.result, local.string(), message)
	}
}

func Test_isValidEmailLocalPartByte(t *testing.T) {
	cases := []struct {
		content byte
		ok      bool
	}{
		{'a', true},
		{'z', true},
		{'0', true},
		{'9', true},
		{'.', true},
		{'-', true},
		{'_', true},
		{'+', true},
		{'!', false},
		{' ', false},
		{'=', false},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		ok := isValidEmailLocalPartByte(c.content)

		assert.Equal(t, c.ok, ok, message)
	}
}

func testBuildParentNodes(texts []string) *ast.Node {
	parent := blocknodes.NewParagraphNode()

	for _, text := range texts {
		if len(text) > 0 && text[0] == '`' {
			parent.AddChild(cmkinlinenodes.NewCodeSpanNode(text))
		} else {
			parent.AddChild(inlinenodes.NewTextNode(text))
		}
	}

	return parent
}

func testFindNode(parent *ast.Node, index int) *ast.Node {
	if index == -1 {
		return nil
	}

	node := parent.FirstChild

	for i := 1; i <= index && node != nil; i++ {
		node = node.Next
	}

	return node
}
