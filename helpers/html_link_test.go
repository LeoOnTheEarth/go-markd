package helpers

import (
	"fmt"
	"strings"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/common"

	"github.com/stretchr/testify/assert"
)

func Test_ParseLinkReferenceDefinitions(t *testing.T) {
	cases := []struct {
		content  string
		links    []*common.Link
		endIndex int
	}{
		{
			"[foo]: /url1\n[bar]: /url2",
			[]*common.Link{
				common.NewLink("foo", "/url1", ""),
				common.NewLink("bar", "/url2", ""),
			},
			25,
		},
		{
			"[foo]: /url1 'title1'\n[bar]: /url2 'title2'",
			[]*common.Link{
				common.NewLink("foo", "/url1", "title1"),
				common.NewLink("bar", "/url2", "title2"),
			},
			43,
		},
		{
			"[foo]: /url1 'title1'\n[bar]: /url2 invalid title",
			[]*common.Link{
				common.NewLink("foo", "/url1", "title1"),
			},
			22,
		},
		{
			"[foo]: /url1 invalid title1 \n[bar]: /url2 invalid title2",
			[]*common.Link{},
			0,
		},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.content)
		links, endIndex := ParseLinkReferenceDefinitions(c.content)

		assert.Equal(t, len(c.links), len(links), message)
		assert.Equal(t, c.endIndex, endIndex, message)

		for i, link := range links {
			assert.Equal(t, c.links[i].Text, link.Text, message)
			assert.Equal(t, c.links[i].Destination, link.Destination, message)
			assert.Equal(t, c.links[i].Title, link.Title, message)
		}
	}
}

func Test_ParseLinkReferenceDefinition(t *testing.T) {
	cases := []struct {
		content                   string
		startIndex                int
		ok                        bool
		label, destination, title string
		endIndex                  int
	}{
		{"[foo]: /bar 'title'", 0, true, "foo", "/bar", "title", 19},
		{`[foo]: /bar "title"`, 0, true, "foo", "/bar", "title", 19},
		{"[foo]: /bar (title)", 0, true, "foo", "/bar", "title", 19},
		{"[foo]: /bar 'title'\nabc", 0, true, "foo", "/bar", "title", 20},
		{"[foo]: \n/bar \n'title'\nabc", 0, true, "foo", "/bar", "title", 22},
		{`[foo]: </bar> "title"`, 0, true, "foo", "/bar", "title", 21},
		// title may be omitted
		{"[foo]: /bar", 0, true, "foo", "/bar", "", 11},
		{"[foo]: /bar \t ", 0, true, "foo", "/bar", "", 14},
		// ignore invalid title
		{"[foo]: /bar \ntitle", 0, true, "foo", "/bar", "", 13},
		{"[foo]: /bar \n'title' abc", 0, true, "foo", "/bar", "", 13},
		// invalid label
		{"[foo] /bar (title)", 0, false, "", "", "", 0},
		{"[fo[o]: /bar (title)", 0, false, "", "", "", 0},
		// invalid destination
		{"[foo]: /b(ar (title)", 0, false, "", "", "", 6},
		{"[foo]: </b<ar> (title)", 0, false, "", "", "", 6},
		{"[foo]: ", 0, false, "", "", "", 6},
		// invalid title
		{"[foo]: /bar 'title", 0, false, "", "", "", 11},
		{"[foo]: /bar title", 0, false, "", "", "", 11},
		{"[foo]: /bar 'title' abc", 0, false, "", "", "", 11},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.content)
		ok, link, endIndex := ParseLinkReferenceDefinition(c.content, c.startIndex)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.endIndex, endIndex, message)

		if ok {
			assert.Equal(t, c.label, link.Text, message)
			assert.Equal(t, c.destination, link.Destination, message)
			assert.Equal(t, c.title, link.Title, message)
		} else {
			assert.Nil(t, link, message)
		}
	}
}

func Test_parseLinkReferenceDefinitionTitle(t *testing.T) {
	cases := []struct {
		content    string
		startIndex int
		ok         bool
		title      string
		endIndex   int
	}{
		{`[T]: /foo "title"`, 9, true, "title", 17},
		{"[T]: /foo \t\n 'title'", 9, true, "title", 20},
		// ignore invalid title
		{"[T]: /foo \n 'title", 9, true, "", 11},
		{"[T]: /foo \n 'title' abc", 9, true, "", 11},
		// invalid close mark
		{`[T]: /foo "title'`, 9, false, "", 9},
		// only allow ' ' or '\t' between title and line ending
		{"[T]: /foo 'title' \tabc", 9, false, "", 9},
		{"[T]: /foo 'title' \t\nabc", 9, true, "title", 20},
		// destination and title is not separated by ' ' or '\t' or '\n'
		{`[T]: /foo"title"`, 9, false, "", 9},
		// no title
		{"[T]: /foo \t ", 9, true, "", 12},
		{"[T]: /foo", 9, true, "", 9},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.content)
		ok, title, endIndex := parseLinkReferenceDefinitionTitle(c.content, c.startIndex)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.title, title, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_ParseLinkLabel(t *testing.T) {
	cases := []struct {
		content    string
		startIndex int
		ok         bool
		label      string
		endIndex   int
	}{
		{"[foo]", 0, true, "foo", 5},
		{"  [foo] ", 0, true, "foo", 7},
		{"[ foo ]", 0, true, " foo ", 7},
		// with backslash characters
		{`[f\[o\]o]`, 0, true, `f\[o\]o`, 9},
		{`[f\_o\_o]`, 0, true, `f\_o\_o`, 9},
		{`[f\o\o]`, 0, true, `f\o\o`, 7},
		// spaces (' ', '\t', '\n') inside the square brackets
		{"[f  o  o]", 0, true, "f  o  o", 9},
		{"[f\no\no]", 0, true, "f\no\no", 7},
		{"[ foo\tbar ]", 0, true, " foo\tbar ", 11},
		// empty line
		{"   ", 0, false, "", 0},
		// empty string indide the square brackets
		{"  []", 0, false, "", 3},
		{"[ \t \n ]", 0, false, "", 6},
		// 999 characters inside the square brackets
		{"[" + strings.Repeat("7", 999) + "]", 0, true, strings.Repeat("7", 999), 1001},
		// 1000 characters inside the square brackets
		{"[" + strings.Repeat("7", 999) + " ]", 0, false, "", 1001},
		// invalid open mark '[' inside the square brackets
		{"[foo[]", 0, false, "", 4},
		// missing close mark ']'
		{"[foo", 0, false, "", 4},
		{"  [   ", 0, false, "", 6},
		{"  [...", 0, false, "", 6},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.content)
		ok, label, endIndex := ParseLinkLabel(c.content, c.startIndex)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.label, label, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_ParseLinkDestination(t *testing.T) {
	cases := []struct {
		content                  string
		startIndex               int
		canEndByRightParenthesis bool
		ok                       bool
		destination              string
		endIndex                 int
	}{
		// skip starting ' ', '\t', and '\n'
		{" \t \n ", 0, false, false, "", 5},
		{" \t \n</url>", 0, false, true, "/url", 10},
		{" \t \n</url> ", 0, false, true, "/url", 10},
		{" \t \n</url>\t", 0, false, true, "/url", 10},
		{" \t \n</url>\n", 0, false, true, "/url", 10},
		// type 1
		{" </url> ", 0, false, true, "/url", 7},
		{"( </url> )", 1, true, true, "/url", 8},
		{" </url ", 0, false, false, "", 7},
		{"( </url )", 1, true, false, "", 9},
		// type 2
		{" /url ", 0, false, true, "/url", 5},
		{"( /url )", 1, true, true, "/url", 6},
		{" /url\bbar ", 0, false, false, "", 5},
		{"( /url\bbar )", 1, true, false, "", 6},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.content)
		ok, destination, endIndex := ParseLinkDestination(c.content, c.startIndex, c.canEndByRightParenthesis)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.destination, destination, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_parseLinkDestinationType1(t *testing.T) {
	cases := []struct {
		content     string
		startIndex  int
		ok          bool
		destination string
		endIndex    int
	}{
		{"</foo>", 1, true, "/foo", 6},
		{"</foo bar>", 1, true, "/foo bar", 10},
		{"(  <https://example.com>  )", 4, true, "https://example.com", 24},
		{"<>", 1, true, "", 2},
		// with backslash characters
		{`</foo\-bar>`, 1, true, "/foo-bar", 11},
		{`</foo\<bar\>>`, 1, true, "/foo<bar>", 13},
		// cannot contain line endings
		{"</foo\nbar>", 1, false, "", 5},
		// cannot contain unescaped '<' or '>'
		{"</foo<bar>", 1, false, "", 5},
		{"</foo>bar>", 1, true, "/foo", 6},
		// missing close mark '>'
		{"</foo", 1, false, "", 5},
		{"<", 1, false, "", 1},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.content)
		ok, destination, endIndex := parseLinkDestinationType1(c.content, c.startIndex)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.destination, destination, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_parseLinkDestinationType2(t *testing.T) {
	cases := []struct {
		content                  string
		startIndex               int
		canEndByRightParenthesis bool
		ok                       bool
		destination              string
		endIndex                 int
	}{
		// canEndByRightParenthesis = true
		// with end space (' ', '\t', or '\n')
		{"(/foo )", 1, true, true, "/foo", 5},
		{"(/foo\t)", 1, true, true, "/foo", 5},
		{"(/foo\n)", 1, true, true, "/foo", 5},
		{"(/foo 'bar')", 1, true, true, "/foo", 5},
		{"(/foo\t 'bar')", 1, true, true, "/foo", 5},
		{"(/foo\n 'bar')", 1, true, true, "/foo", 5},
		// with end parentheses
		{"(/foo)", 1, true, true, "/foo", 5},
		{"()", 1, true, true, "", 1},
		// with backslash characters
		{`(/foo\/bar 'bar')`, 1, true, true, `/foo/bar`, 10},
		{`(/foo\=bar 'bar')`, 1, true, true, "/foo=bar", 10},
		{`(/foo\(bar\) 'bar')`, 1, true, true, "/foo(bar)", 12},
		// with nested parentheses
		{"(/foo(()) )", 1, true, true, "/foo(())", 9},
		{"(/foo(())\t)", 1, true, true, "/foo(())", 9},
		{"(/foo(())\n)", 1, true, true, "/foo(())", 9},
		{"(/foo(()) 'bar')", 1, true, true, "/foo(())", 9},
		{"(/foo(())\t 'bar')", 1, true, true, "/foo(())", 9},
		{"(/foo(())\n 'bar')", 1, true, true, "/foo(())", 9},
		{"(/foo(())", 1, true, true, "/foo(())", 9},
		{"(/foo(()))", 1, true, true, "/foo(())", 9},
		{"(/foo((())", 1, true, false, "", 10},
		{"(/foo(() ", 1, true, false, "", 8},
		{"(/foo(()\t", 1, true, false, "", 8},
		{"(/foo(()\n", 1, true, false, "", 8},
		// with ASCII control characters
		{"(/foo\x00bar)", 1, true, false, "", 5},
		{"(/foo\abar)", 1, true, false, "", 5},
		{"(/foo\bbar)", 1, true, false, "", 5},
		{"(/foo\vbar)", 1, true, false, "", 5},
		{"(/foo\rbar)", 1, true, false, "", 5},
		{"(/foo\x1fbar)", 1, true, false, "", 5},
		{"(/foo\x7fbar)", 1, true, false, "", 5},

		// canEndByRightParenthesis = false
		// with end space (' ', '\t', or '\n')
		{"[T]: /foo ", 5, false, true, "/foo", 9},
		{"[T]: /foo\t", 5, false, true, "/foo", 9},
		{"[T]: /foo\n", 5, false, true, "/foo", 9},
		{"[T]: /foo 'bar'", 5, false, true, "/foo", 9},
		{"[T]: /foo\t 'bar'", 5, false, true, "/foo", 9},
		{"[T]: /foo\n 'bar'", 5, false, true, "/foo", 9},
		// with end parentheses
		{"[T]: /foo", 5, false, true, "/foo", 9},
		{"[T]: ", 5, false, true, "", 5},
		// with backslash characters
		{`[T]: /foo\/bar 'bar'`, 5, false, true, `/foo/bar`, 14},
		{`[T]: /foo\=bar 'bar'`, 5, false, true, "/foo=bar", 14},
		{`[T]: /foo\(bar\) 'bar'`, 5, false, true, "/foo(bar)", 16},
		// with nested parentheses
		{"[T]: /foo(()) ", 5, false, true, "/foo(())", 13},
		{"[T]: /foo(())\t", 5, false, true, "/foo(())", 13},
		{"[T]: /foo(())\n", 5, false, true, "/foo(())", 13},
		{"[T]: /foo(()) 'bar'", 5, false, true, "/foo(())", 13},
		{"[T]: /foo(())\t 'bar'", 5, false, true, "/foo(())", 13},
		{"[T]: /foo(())\n 'bar'", 5, false, true, "/foo(())", 13},
		{"[T]: /foo(()", 5, false, false, "", 12},
		{"[T]: /foo(())", 5, false, true, "/foo(())", 13},
		{"[T]: /foo((()", 5, false, false, "", 13},
		{"[T]: /foo(()))", 5, false, false, "", 13},
		{"[T]: /foo((())", 5, false, false, "", 14},
		{"[T]: /foo(() ", 5, false, false, "", 12},
		{"[T]: /foo(()\t", 5, false, false, "", 12},
		{"[T]: /foo(()\n", 5, false, false, "", 12},
		// with ASCII control characters
		{"[T]: /foo\x00bar", 5, false, false, "", 9},
		{"[T]: /foo\abar", 5, false, false, "", 9},
		{"[T]: /foo\bbar", 5, false, false, "", 9},
		{"[T]: /foo\vbar", 5, false, false, "", 9},
		{"[T]: /foo\rbar", 5, false, false, "", 9},
		{"[T]: /foo\x1fbar", 5, false, false, "", 9},
		{"[T]: /foo\x7fbar", 5, false, false, "", 9},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.content)
		ok, destination, endIndex := parseLinkDestinationType2(c.content, c.startIndex, c.canEndByRightParenthesis)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.destination, destination, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_ParseLinkTitle(t *testing.T) {
	cases := []struct {
		content    string
		startIndex int
		ok         bool
		title      string
		endIndex   int
	}{
		{`"title"`, 0, true, `title`, 7},
		{`'title'`, 0, true, `title`, 7},
		{`(title)`, 0, true, `title`, 7},
		{`"title"_foo`, 0, true, `title`, 7},
		{`'title'_foo`, 0, true, `title`, 7},
		{`(title)_foo`, 0, true, `title`, 7},
		// with backslash characters
		{`"tit\\le"`, 0, true, `tit\le`, 9},
		{`'tit\\le'`, 0, true, `tit\le`, 9},
		{`(tit\\le)`, 0, true, `tit\le`, 9},
		// with backslash-escaped parentheses
		{`(tit\(le)`, 0, true, "tit(le", 9},
		{`(tit\)le)`, 0, true, "tit)le", 9},
		// with non-backslash characters
		{`"tit\le"`, 0, true, `tit\le`, 8},
		{`'tit\le'`, 0, true, `tit\le`, 8},
		{`(tit\le)`, 0, true, `tit\le`, 8},
		// with parentheses
		{`(tit)le)`, 0, true, "tit", 5},
		{`(tit(le)`, 0, false, "", 4},
		// startIndex >= len(text)
		{`"title"`, 7, true, "", 7},
		{`"title"`, 8, true, "", 7},
		{`"title"`, 10, true, "", 7},
		// invalid open mark
		{`{title}`, 0, false, "", 0},
		{`)title(`, 0, false, "", 0},
		// invalid close mark
		{`"title'`, 0, false, "", 7},
		{`"title`, 0, false, "", 6},
		{`'title"`, 0, false, "", 7},
		{`'title`, 0, false, "", 6},
		{`(title(`, 0, false, "", 6},
		{`(title`, 0, false, "", 6},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.content)
		ok, title, endIndex := ParseLinkTitle(c.content, c.startIndex)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.title, title, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}
