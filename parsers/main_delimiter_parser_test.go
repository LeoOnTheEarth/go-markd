package parsers

import (
	"fmt"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/delimiterparsers"

	"github.com/stretchr/testify/assert"
)

type testMainDelimiterParserParseTestCase struct {
	content        string
	paragraph      *ast.Node
	delimiterStack *ast.DelimiterStack
}

func Test_MainDelimiterParser_Parse_Case1(t *testing.T) {
	mainDelimiterParser := NewMainDelimiterParser()
	delimiterParser1 := &testDelimiterParser1{
		newNodeMaker: func(opener *ast.Delimiter, closer *ast.Delimiter) *ast.Node {
			if opener.Length >= 2 && closer.Length >= 2 {
				return ast.NewInlineNode('*', inlineNode1, "")
			} else if opener.Length >= 1 && closer.Length >= 1 {
				return ast.NewInlineNode('*', inlineNode2, "")
			}
			return nil
		},
	}
	mainDelimiterParser.Add("*", delimiterParser1)
	cases := newMainDelimiterParserParseTestCases()
	case1 := cases[0]
	case2 := cases[1]

	// ***foo***bar***
	mainDelimiterParser.Parse(case1.delimiterStack.Bottom(), case1.delimiterStack)

	message := fmt.Sprintf("case[0] %q", case1.content)
	assert.Equal(t, inlineNode2, case1.paragraph.FirstChild.Code, message)
	assert.Equal(t, inlineNode1, case1.paragraph.FirstChild.FirstChild.Code, message)
	assert.Equal(t, inlinenodes.Text, case1.paragraph.FirstChild.FirstChild.FirstChild.Code, message)
	assert.Equal(t, "foo", case1.paragraph.FirstChild.FirstChild.FirstChild.Text, message)
	assert.Equal(t, inlinenodes.Text, case1.paragraph.FirstChild.Next.Code, message)
	assert.Equal(t, "bar", case1.paragraph.FirstChild.Next.Text, message)
	assert.Equal(t, inlinenodes.Text, case1.paragraph.FirstChild.Next.Next.Code, message)
	assert.Equal(t, inlinenodes.Text, case1.paragraph.LastChild.Code, message)
	assert.Equal(t, "***", case1.paragraph.FirstChild.Next.Next.Text, message)
	assert.Equal(t, "***", case1.paragraph.LastChild.Text, message)

	// ****foo**bar****
	mainDelimiterParser.Parse(case2.delimiterStack.Bottom(), case2.delimiterStack)

	message = fmt.Sprintf("case[1] %q", case2.content)
	assert.Equal(t, inlineNode1, case2.paragraph.FirstChild.Code, message)
	assert.Equal(t, inlineNode1, case2.paragraph.FirstChild.FirstChild.Code, message)
	assert.Equal(t, inlinenodes.Text, case2.paragraph.FirstChild.FirstChild.FirstChild.Code, message)
	assert.Equal(t, "foo", case2.paragraph.FirstChild.FirstChild.FirstChild.Text, message)
	assert.Equal(t, inlinenodes.Text, case2.paragraph.FirstChild.FirstChild.FirstChild.Next.Code, message)
	assert.Equal(t, "**", case2.paragraph.FirstChild.FirstChild.FirstChild.Next.Text, message)
	assert.Equal(t, inlinenodes.Text, case2.paragraph.FirstChild.FirstChild.FirstChild.Next.Next.Code, message)
	assert.Equal(t, "bar", case2.paragraph.FirstChild.FirstChild.FirstChild.Next.Next.Text, message)
	assert.Equal(t, inlinenodes.Text, case2.paragraph.FirstChild.FirstChild.LastChild.Code, message)
	assert.Equal(t, "bar", case2.paragraph.FirstChild.FirstChild.LastChild.Text, message)
}

func newMainDelimiterParserParseTestCases() []*testMainDelimiterParserParseTestCase {
	paragraph1 := blocknodes.NewParagraphNode()
	stack1 := ast.NewDelimiterStack()
	n11 := inlinenodes.NewTextNode("***")
	d11 := ast.NewDelimiter(testDelimiter1, '*', 3, true, false, true, false, '\n', 'f', 0, n11)
	n12 := inlinenodes.NewTextNode("foo")
	n13 := inlinenodes.NewTextNode("***")
	d13 := ast.NewDelimiter(testDelimiter1, '*', 3, true, true, true, true, 'o', 'b', 6, n13)
	n14 := inlinenodes.NewTextNode("bar")
	n15 := inlinenodes.NewTextNode("***")
	d15 := ast.NewDelimiter(testDelimiter1, '*', 3, false, true, false, true, 'r', '\n', 12, n15)
	paragraph1.AddChild(n11)
	paragraph1.AddChild(n12)
	paragraph1.AddChild(n13)
	paragraph1.AddChild(n14)
	paragraph1.AddChild(n15)
	stack1.Push(d11)
	stack1.Push(d13)
	stack1.Push(d15)

	paragraph2 := blocknodes.NewParagraphNode()
	stack2 := ast.NewDelimiterStack()
	n21 := inlinenodes.NewTextNode("****")
	d21 := ast.NewDelimiter(testDelimiter1, '*', 4, true, false, true, false, '\n', 'f', 0, n21)
	n22 := inlinenodes.NewTextNode("foo")
	n23 := inlinenodes.NewTextNode("**")
	d23 := ast.NewDelimiter(testDelimiter1, '*', 2, true, true, true, true, 'o', 'b', 7, n23)
	n24 := inlinenodes.NewTextNode("bar")
	n25 := inlinenodes.NewTextNode("****")
	d25 := ast.NewDelimiter(testDelimiter1, '*', 4, false, true, false, true, 'r', '\n', 12, n25)
	paragraph2.AddChild(n21)
	paragraph2.AddChild(n22)
	paragraph2.AddChild(n23)
	paragraph2.AddChild(n24)
	paragraph2.AddChild(n25)
	stack2.Push(d21)
	stack2.Push(d23)
	stack2.Push(d25)

	return []*testMainDelimiterParserParseTestCase{
		{"***foo***bar***", paragraph1, stack1},
		{"****foo**bar****", paragraph2, stack2},
	}
}

func Test_MainDelimiterParser_parseInlineNode(t *testing.T) {
	// parser not found
	openerNode := ast.NewInlineNode('*', inlinenodes.Text, "**")
	opener := ast.NewDelimiter(testDelimiter1, '*', 2, true, false, true, false, 0, 0, 0, openerNode)
	closerNode := ast.NewInlineNode('*', inlinenodes.Text, "**")
	closer := ast.NewDelimiter(testDelimiter1, '*', 2, false, true, false, true, 0, 0, 0, closerNode)
	node1 := inlinenodes.NewTextNode("foo")
	openerNode.AddNext(node1)
	node1.AddNext(closerNode)
	mainDelimiterParser := NewMainDelimiterParser()
	mainDelimiterParser.parseInlineNode(opener, closer)

	assert.Equal(t, node1.Previous, openerNode)
	assert.Equal(t, node1.Next, closerNode)

	// parser found, new node is nil
	mainDelimiterParser = NewMainDelimiterParser()
	delimiterParser1 := &testDelimiterParser1{}
	mainDelimiterParser.Add("*", delimiterParser1)
	mainDelimiterParser.parseInlineNode(opener, closer)

	assert.Equal(t, node1.Previous, openerNode)
	assert.Equal(t, node1.Next, closerNode)

	// parser found, new node is not nil
	opener = ast.NewDelimiter(testDelimiter1, '*', 3, true, false, true, false, 0, 0, 0, openerNode)
	closer = ast.NewDelimiter(testDelimiter1, '*', 3, false, true, false, true, 0, 0, 0, closerNode)
	openerNode.AddNext(node1)
	node1.AddNext(closerNode)
	mainDelimiterParser = NewMainDelimiterParser()
	delimiterParser1 = &testDelimiterParser1{
		newNodeMaker: func(opener *ast.Delimiter, closer *ast.Delimiter) *ast.Node {
			return ast.NewInlineNode('*', inlineNode1, "")
		},
	}
	mainDelimiterParser.Add("*", delimiterParser1)
	mainDelimiterParser.parseInlineNode(opener, closer)

	assert.Nil(t, openerNode.Next)
	assert.Nil(t, openerNode.Previous)
	assert.Equal(t, 0, opener.Length)
	assert.Nil(t, closerNode.Next)
	assert.Nil(t, closerNode.Previous)
	assert.Equal(t, 0, closer.Length)

	if node1.Parent == nil {
		assert.NotNil(t, node1.Parent)
	} else {
		assert.NotNil(t, node1.Parent.Parent)
	}
}

func Test_MainDelimiterParser_findDelimiterParser(t *testing.T) {
	var parser delimiterparsers.DelimiterParser

	mainDelimiterParser := NewMainDelimiterParser()
	delimiterParser1 := &testDelimiterParser1{}
	delimiterParser2 := &testDelimiterParser1{}
	delimiterParser3 := &testDelimiterParser1{}

	mainDelimiterParser.Add("#", delimiterParser1)
	mainDelimiterParser.Add("@", delimiterParser2)
	mainDelimiterParser.Add("#", delimiterParser3)

	cases := map[rune]delimiterparsers.DelimiterParser{
		'#': delimiterParser3,
		'@': delimiterParser2,
		'!': nil,
	}

	for mark, expectedParser := range cases {
		parser = mainDelimiterParser.findDelimiterParser(mark)
		assert.Equal(t, expectedParser, parser)
	}
}

func Test_MainDelimiterParser_AddDelimiterParser(t *testing.T) {
	mainDelimiterParser := NewMainDelimiterParser()
	delimiterParser1 := &testDelimiterParser1{}
	delimiterParser2 := &testDelimiterParser1{}
	delimiterParser3 := &testDelimiterParser1{}

	mainDelimiterParser.Add("#", delimiterParser1)
	mainDelimiterParser.Add("@", delimiterParser2)
	mainDelimiterParser.Add("#", delimiterParser3)
	mainDelimiterParser.Add("@!", nil)

	cases := []struct {
		mark   rune
		parser delimiterparsers.DelimiterParser
		ok     bool
	}{
		{'#', delimiterParser3, true},
		{'@', delimiterParser2, true},
		{'!', nil, false},
	}

	for _, c := range cases {
		parser, ok := mainDelimiterParser.delimiterParsers[c.mark]
		assert.Equal(t, c.ok, ok)

		if c.ok {
			assert.Equal(t, c.parser, parser)
		}
	}
}

const (
	inlineNode1    ast.NodeCode = 9201
	inlineNode2    ast.NodeCode = 9202
	testDelimiter1 ast.NodeCode = 9301
)

type testDelimiterParser1 struct {
	newNodeMaker func(opener *ast.Delimiter, closer *ast.Delimiter) *ast.Node
}

func (p *testDelimiterParser1) Parse(opener *ast.Delimiter, closer *ast.Delimiter) (node *ast.Node) {
	if p.newNodeMaker != nil {
		node = p.newNodeMaker(opener, closer)
	}

	if opener.Length >= 2 && closer.Length >= 2 {
		opener.Length -= 2
		closer.Length -= 2
	} else if opener.Length >= 1 && closer.Length >= 1 {
		opener.Length -= 1
		closer.Length -= 1
	}

	return node
}
