package inlineparsers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"

	"github.com/stretchr/testify/assert"
)

func Test_InlineParserProvider_findInlineParsers(t *testing.T) {
	var index int
	var parser InlineParser

	inlineParserProvider := NewInlineParserProvider()
	inlineParser1 := &testInlineParser1{}
	inlineParser2 := &testInlineParser1{}

	inlineParserProvider.Add("#", inlineParser1, 100)
	inlineParserProvider.Add("#@", inlineParser2, 200)

	cases := map[rune][]InlineParser{
		'#': {inlineParser2, inlineParser1},
		'@': {inlineParser2},
		'!': {},
	}

	for mark, parsers := range cases {
		for expectedIndex, expectedParser := range parsers {
			for index, parser = range inlineParserProvider.Find(mark) {
				if index == expectedIndex {
					assert.Equal(t, expectedParser, parser)
					break
				}
			}
		}
	}
}

func Test_InlineParserProvider_AddInlineParser(t *testing.T) {
	inlineParserProvider := NewInlineParserProvider()
	inlineParser1 := &testInlineParser1{node: inlinenodes.NewTextNode("foo")}
	inlineParser2 := &testInlineParser1{node: inlinenodes.NewTextNode("bar")}

	inlineParserProvider.Add("`", inlineParser1, 100)
	inlineParserProvider.Add("`*", inlineParser2, 200)
	inlineParserProvider.Add("@", nil, 300)

	cases := []struct {
		mark    rune
		parsers []InlineParser
		ok      bool
	}{
		{'`', []InlineParser{inlineParser2, inlineParser1}, true},
		{'*', []InlineParser{inlineParser2}, true},
		{'@', []InlineParser{}, false},
	}

	for _, c := range cases {
		_, ok := inlineParserProvider.inlineParsers[c.mark]
		assert.Equal(t, c.ok, ok)

		if c.ok {
			count := 0
			for i, parser := range inlineParserProvider.inlineParsers[c.mark].Values() {
				assert.Equal(t, c.parsers[i], parser)
				count++
			}
			assert.Equal(t, len(c.parsers), count)
		}
	}
}

type testInlineParser1 struct {
	node           *ast.Node
	newCursorIndex int
}

func (p *testInlineParser1) Parse(cursor *common.Cursor, ctx *Context) *ast.Node {
	cursor.AdvanceTo(p.newCursorIndex)

	return p.node
}
