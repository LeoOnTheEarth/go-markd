package convertor

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/parsers/blockparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/delimiterparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
	"github.com/LeoOnTheEarth/go-markd/prioritizedlist"
	"github.com/LeoOnTheEarth/go-markd/setting"

	"github.com/stretchr/testify/assert"
)

func Test_NewEnvironment(t *testing.T) {
	env, err := NewEnvironment([]setting.Setting{})

	assert.NotNil(t, env)
	assert.Nil(t, err)
	assert.NotNil(t, env.MainDelimiterParser())
	assert.NotNil(t, env.MainRenderer())
}

func Test_NewEnvironment_WithError(t *testing.T) {
	env, err := NewEnvironment([]setting.Setting{setting.NewInvalidSettingForTesting()})

	assert.Nil(t, env)
	assert.Equal(t, setting.InvalidSettingForTestingError, err)
}

func Test_Parse(t *testing.T) {
	env, _ := NewEnvironment([]setting.Setting{})
	node := env.Parse(strings.NewReader("foo\nbar\n\nfoobar"))

	assert.Equal(t, 2, node.ChildCount())
	assert.Equal(t, blocknodes.Paragraph, node.FirstChild.Code)
	assert.Equal(t, inlinenodes.Text, node.FirstChild.FirstChild.Code)
	assert.Equal(t, "foo\nbar", node.FirstChild.FirstChild.Text)
	assert.Equal(t, blocknodes.Paragraph, node.LastChild.Code)
	assert.Equal(t, inlinenodes.Text, node.LastChild.FirstChild.Code)
	assert.Equal(t, "foobar", node.LastChild.FirstChild.Text)
}

func Test_Render(t *testing.T) {
	env, _ := NewEnvironment([]setting.Setting{})
	node1 := blocknodes.NewDocumentNode()
	node2 := blocknodes.NewParagraphNode()
	node3 := blocknodes.NewIndentedCodeNode()
	node3.Text = "foo\nbar\nfoobar"
	node4 := inlinenodes.NewTextNode("foobar")
	node2.AddChild(node4)
	node1.AddChild(node2)
	node1.AddChild(node3)
	expectedHtml := "<p>foobar</p>\n<pre><code>foo\nbar\nfoobar\n</code></pre>\n"

	assert.Equal(t, expectedHtml, env.Render(node1))
}

func Test_Dump(t *testing.T) {
	env, _ := NewEnvironment([]setting.Setting{})
	node1 := ast.NewNode(ast.NodeTypeBlock, rune(0), blocknodes.Paragraph)
	node2 := ast.NewNode(ast.NodeTypeBlock, '@', testNode1)
	node3 := ast.NewNode(ast.NodeTypeInline, rune(0), inlinenodes.Text)
	node4 := ast.NewNode(ast.NodeTypeInline, '=', testNode2)

	assert.Equal(t, "<Paragraph block mark=\"NULL\" line=\"0:0\">\n", env.Dump(node1))
	assert.Equal(t, "<9101 block mark=\"@\" line=\"0:0\">\n", env.Dump(node2))
	assert.Equal(t, "<Text inline mark=\"NULL\">\n", env.Dump(node3))
	assert.Equal(t, "<9102 inline mark=\"=\">\n", env.Dump(node4))
}

func Test_Environment_AddSetting(t *testing.T) {
	s := setting.NewValidSettingForTesting()
	env, _ := NewEnvironment([]setting.Setting{})

	env.AddSetting(s)

	assert.Equal(t, s, env.Setting("ValidSettingForTesting"))
	assert.Nil(t, env.Setting("InvalidSettingName"))
}

func Test_Environment_AddBlockStartParser(t *testing.T) {
	env, _ := NewEnvironment([]setting.Setting{})
	codeStartParser := blockparsers.NewCodeStartParser()

	env.AddBlockStartParser("#@", codeStartParser, 100)

	fieldBlockStartParsers := reflect.ValueOf(env.mainBlockParser).Elem().FieldByName("blockStartParsers")
	ptrBlockStartParsers := unsafe.Pointer(fieldBlockStartParsers.UnsafeAddr())
	blockStartParsers := *(*map[rune]*prioritizedlist.PrioritizedList[blockparsers.StartParser])(ptrBlockStartParsers)

	for _, mark := range []rune{'#', '@'} {
		_, ok := blockStartParsers[mark]
		assert.True(t, ok)

		for _, parser := range blockStartParsers[mark].Values() {
			assert.Equal(t, codeStartParser, parser)
			break
		}
	}

	_, ok := blockStartParsers['!']
	assert.False(t, ok)
}

func Test_Environment_ReplaceCodeStartParser(t *testing.T) {
	env, _ := NewEnvironment([]setting.Setting{})
	newCodeStartParser := blockparsers.NewCodeStartParser()

	env.ReplaceCodeStartParser(newCodeStartParser)

	fieldCodeStartParser := reflect.ValueOf(env.mainBlockParser).Elem().FieldByName("codeStartParser")
	ptrCodeStartParser := unsafe.Pointer(fieldCodeStartParser.UnsafeAddr())
	codeStartParser := *(**blockparsers.CodeStartParser)(ptrCodeStartParser)

	assert.Equal(t, newCodeStartParser, codeStartParser)
}

func Test_Environment_ReplaceDocumentContinueParserMaker(t *testing.T) {
	env, _ := NewEnvironment([]setting.Setting{})
	newDocumentContinueParserMaker := &blockparsers.DefaultDocumentContinueParserMaker{}

	env.ReplaceDocumentContinueParserMaker(newDocumentContinueParserMaker)

	fieldDocumentContinueParserMaker := reflect.ValueOf(env.mainBlockParser).Elem().FieldByName("documentContinueParserMaker")
	ptrDocumentContinueParserMaker := unsafe.Pointer(fieldDocumentContinueParserMaker.UnsafeAddr())
	documentContinueParserMaker := *(**blockparsers.DefaultDocumentContinueParserMaker)(ptrDocumentContinueParserMaker)

	assert.Equal(t, newDocumentContinueParserMaker, documentContinueParserMaker)
}

func Test_Environment_AddInlineParser(t *testing.T) {
	env, _ := NewEnvironment([]setting.Setting{})
	inlineParser1 := &testInlineParser1{}

	env.AddInlineParser("#@", inlineParser1, 100)

	fieldInlineParsers := reflect.ValueOf(env.inlineParserProvider).Elem().FieldByName("inlineParsers")
	ptrInlineParsers := unsafe.Pointer(fieldInlineParsers.UnsafeAddr())
	inlineParsers := *(*map[rune]*prioritizedlist.PrioritizedList[inlineparsers.InlineParser])(ptrInlineParsers)

	for _, mark := range []rune{'#', '@'} {
		_, ok := inlineParsers[mark]
		assert.True(t, ok)

		for _, parser := range inlineParsers[mark].Values() {
			assert.Equal(t, inlineParser1, parser)
			break
		}
	}

	_, ok := inlineParsers['!']
	assert.False(t, ok)
}

func Test_Environment_AddDelimiterParser(t *testing.T) {
	env, _ := NewEnvironment([]setting.Setting{})
	delimiterParser1 := &testDelimiterParser1{}

	env.AddDelimiterParser("#@", delimiterParser1)

	fieldDelimiterParsers := reflect.ValueOf(env.MainDelimiterParser()).Elem().FieldByName("delimiterParsers")
	ptrDelimiterParsers := unsafe.Pointer(fieldDelimiterParsers.UnsafeAddr())
	delimiterParsers := *(*map[rune]delimiterparsers.DelimiterParser)(ptrDelimiterParsers)

	for _, mark := range []rune{'#', '@'} {
		parser, ok := delimiterParsers[mark]
		assert.True(t, ok)
		assert.Equal(t, delimiterParser1, parser)
	}

	_, ok := delimiterParsers['!']
	assert.False(t, ok)
}

func Test_Environment_AddRenderer(t *testing.T) {
	env, _ := NewEnvironment([]setting.Setting{})
	renderer1 := &testRenderer1{}
	node1 := ast.NewNode(ast.NodeTypeBlock, rune(0), blocknodes.Paragraph)
	node2 := ast.NewNode(ast.NodeTypeBlock, '@', testNode1)
	node3 := ast.NewNode(ast.NodeTypeInline, rune(0), inlinenodes.Text)
	node4 := ast.NewNode(ast.NodeTypeInline, '=', testNode2)

	node3.Text = "foobar"
	node1.AddChild(node3)

	env.AddRenderer(blocknodes.IndentedCode, renderer1)
	env.AddRenderer(testNode1, renderer1)

	assert.Equal(t, "<p>foobar</p>", env.Render(node1))
	assert.Equal(t, "<test code=9101 mark='@' />", env.Render(node2))
	assert.Equal(t, "", env.Render(node4))
}

func Test_Environment_AddNodeNames(t *testing.T) {
	env, _ := NewEnvironment([]setting.Setting{})
	names := map[ast.NodeCode]string{
		blocknodes.Paragraph:    "testParagraph",
		blocknodes.IndentedCode: "testIndentedCode",
		testNode1:               "testNode1",
	}

	env.AddNodeNames(names)

	assert.Equal(t, "testParagraph", env.nameProvider.Name(blocknodes.Paragraph))
	assert.Equal(t, "testIndentedCode", env.nameProvider.Name(blocknodes.IndentedCode))
	assert.Equal(t, "Document", env.nameProvider.Name(blocknodes.Document))
	assert.Equal(t, "Text", env.nameProvider.Name(inlinenodes.Text))
	assert.Equal(t, "testNode1", env.nameProvider.Name(testNode1))
	assert.Equal(t, "9102", env.nameProvider.Name(testNode2))
}

func Test_Environment_AddNodeDumper(t *testing.T) {
	env, _ := NewEnvironment([]setting.Setting{})
	node := ast.NewNode(ast.NodeTypeBlock, '@', blocknodes.Paragraph)

	env.AddNodeDumper(blocknodes.Document, testNodeDumper)
	env.AddNodeDumper(blocknodes.Paragraph, testNodeDumper)
	env.AddNodeDumper(inlinenodes.Text, testNodeDumper)

	fieldDumpers := reflect.ValueOf(env.Dumper()).Elem().FieldByName("dumpers")
	ptrDumpers := unsafe.Pointer(fieldDumpers.UnsafeAddr())
	dumpers := *(*map[ast.NodeCode]ast.NodeDumper)(ptrDumpers)

	for _, code := range []ast.NodeCode{inlinenodes.Text, blocknodes.Paragraph, blocknodes.Document} {
		dumper, ok := dumpers[code]
		assert.True(t, ok)
		assert.Equal(t, "<test-1102 mark='@'>", dumper(node))
	}

	_, ok := dumpers[blocknodes.IndentedCode]
	assert.False(t, ok)
}

const (
	testNode1 ast.NodeCode = 9101
	testNode2 ast.NodeCode = 9102
)

type testInlineParser1 struct {
}

func (p *testInlineParser1) Parse(cursor *common.Cursor, ctx *inlineparsers.Context) *ast.Node {
	return nil
}

type testDelimiterParser1 struct{}

func (p *testDelimiterParser1) Parse(opener *ast.Delimiter, closer *ast.Delimiter) *ast.Node {
	return nil
}

type testRenderer1 struct{}

func (p *testRenderer1) Render(node *ast.Node) string {
	return fmt.Sprintf(`<test code=%d mark=%q />`, node.Code, node.Mark)
}

func testNodeDumper(node *ast.Node) string {
	return fmt.Sprintf(`<test-%d mark=%q>`, node.Code, node.Mark)
}
