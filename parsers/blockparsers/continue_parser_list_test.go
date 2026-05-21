package blockparsers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"

	"github.com/stretchr/testify/assert"
)

func Test_ContinueParserList_Add(t *testing.T) {
	paragraphContinueParser := NewParagraphContinueParser()
	test1Parser1 := newTest1ContinueParser(true)
	test1Parser2 := newTest1ContinueParser(false)
	list := NewContinueParserList(NewDocumentContinueParser())
	ctx := NewContext(list)

	test1Parser1.Node().SetLineNumber(1)
	paragraphContinueParser.Node().SetLineNumber(4)
	paragraphContinueParser.AddLine("bar")
	test1Parser2.Node().SetLineNumber(9)

	ctx.SetCursor("foo", 3)
	list.Add(test1Parser1, ctx)
	ctx.SetCursor("bar", 8)
	list.Add(paragraphContinueParser, ctx)
	ctx.SetCursor("foobar", 10)
	list.Add(test1Parser2, ctx)

	assert.Equal(t, 1, test1Parser1.Node().StartLineNumber)
	assert.Equal(t, 10, test1Parser1.Node().EndLineNumber)
	assert.Equal(t, 4, paragraphContinueParser.Node().StartLineNumber)
	assert.Equal(t, 8, paragraphContinueParser.Node().EndLineNumber)
	assert.Equal(t, 9, test1Parser2.Node().StartLineNumber)
	assert.Equal(t, 10, test1Parser2.Node().EndLineNumber)
	assert.Equal(t, 1, len(list.Closed()))

	count := 0
	for item := list.first; item != nil; item = item.next {
		count++
	}
	assert.Equal(t, 2, count)
}

func Test_ContinueParserList_Add_panic(t *testing.T) {
	assert.Panics(t, func() {
		paragraphContinueParser := NewParagraphContinueParser()
		test1Parser := newTest1ContinueParser(true)
		list := NewContinueParserList(NewDocumentContinueParser())
		ctx := NewContext(list)
		ctx.SetCursor("foo", 1)

		list.Add(paragraphContinueParser, ctx)
		list.currentContinuable = nil

		list.Add(test1Parser, ctx)
	})
}

func Test_ContinueParserList_TryContinue_AllContinue(t *testing.T) {
	documentContinueParser := NewDocumentContinueParser()
	test2Parser1 := newTest2ContinueParser(Continue)
	test2Parser1.Node().SetLineNumber(1)
	test2Parser2 := newTest2ContinueParser(Continue)
	test2Parser2.Node().SetLineNumber(3)
	list := NewContinueParserList(documentContinueParser)
	ctx := NewContext(list)
	ctx.SetCursor("foo", 5)

	list.Add(test2Parser1, ctx)
	list.Add(test2Parser2, ctx)

	skip := list.TryContinue(ctx)

	assert.False(t, skip)
	assert.Equal(t, test2Parser2, list.CurrentContinuable())
}

func Test_ContinueParserList_TryContinue_Discontinue(t *testing.T) {
	documentContinueParser := NewDocumentContinueParser()
	test2Parser1 := newTest2ContinueParser(Continue)
	test2Parser1.Node().SetLineNumber(1)
	test2Parser2 := newTest2ContinueParser(Discontinue)
	test2Parser2.Node().SetLineNumber(3)
	list := NewContinueParserList(documentContinueParser)
	ctx := NewContext(list)
	ctx.SetCursor("foo", 5)

	list.Add(test2Parser1, ctx)
	list.Add(test2Parser2, ctx)

	skip := list.TryContinue(ctx)

	assert.False(t, skip)
	assert.Equal(t, test2Parser1, list.CurrentContinuable())
	assert.Equal(t, 4, test2Parser2.Node().EndLineNumber)
}

func Test_ContinueParserList_TryContinue_Close(t *testing.T) {
	documentContinueParser := NewDocumentContinueParser()
	test2Parser1 := newTest2ContinueParser(Continue)
	test2Parser1.Node().SetLineNumber(1)
	test2Parser2 := newTest2ContinueParser(Close)
	test2Parser2.Node().SetLineNumber(3)
	list := NewContinueParserList(documentContinueParser)
	ctx := NewContext(list)
	ctx.SetCursor("foo", 5)

	list.Add(test2Parser1, ctx)
	list.Add(test2Parser2, ctx)

	skip := list.TryContinue(ctx)

	assert.True(t, skip)
	assert.Equal(t, test2Parser1, list.CurrentContinuable())
	assert.Equal(t, 5, test2Parser2.Node().EndLineNumber)
}

func Test_ContinueParserList_TryContinue_WithEmptyList(t *testing.T) {
	list := NewContinueParserList(NewDocumentContinueParser())
	ctx := NewContext(list)
	ctx.SetCursor("foo", 1)

	assert.False(t, list.TryContinue(ctx))
}

func Test_ContinueParserList_CloseAll(t *testing.T) {
	documentContinueParser := NewDocumentContinueParser()
	test1Parser1 := newTest1ContinueParser(true)
	test1Parser2 := newTest1ContinueParser(false)
	list := NewContinueParserList(documentContinueParser)
	ctx := NewContext(list)

	test1Parser1.Node().SetLineNumber(1)
	test1Parser2.Node().SetLineNumber(5)

	ctx.SetCursor("foo", 3)
	list.Add(test1Parser1, ctx)
	ctx.SetCursor("bar", 8)
	list.Add(test1Parser2, ctx)

	list.CloseAll(ctx)

	assert.Nil(t, list.currentContinuable)
	assert.Nil(t, list.first)
	assert.Nil(t, list.last)
	assert.Equal(t, 8, documentContinueParser.Node().EndLineNumber)
}

func Test_ContinueParserList_CloseDiscontinuable(t *testing.T) {
	test1Parser1 := newTest1ContinueParser(true)
	test1Parser2 := newTest1ContinueParser(false)
	test1Parser3 := newTest1ContinueParser(true)
	list := NewContinueParserList(NewDocumentContinueParser())
	ctx := NewContext(list)
	ctx.SetCursor("foo", 1)

	list.Add(test1Parser1, ctx)
	list.Add(test1Parser2, ctx)
	list.Add(test1Parser3, ctx)

	// set currentContinuable to test1Parser1
	list.currentContinuable = list.last.prev.prev

	assert.Equal(t, test1Parser1, list.currentContinuable.parser)

	list.CloseDiscontinuable(ctx)

	count := 0
	for item := list.first; item != nil; item = item.next {
		count++
	}
	assert.Equal(t, 1, count)
}

func Test_ContinueParserList_CloseLast(t *testing.T) {
	test1Parser1 := newTest1ContinueParser(false)
	test1Parser2 := newTest1ContinueParser(true)
	list := NewContinueParserList(NewDocumentContinueParser())
	ctx := NewContext(list)
	ctx.SetCursor("foo", 1)

	list.CloseLast(ctx)
	assert.Nil(t, list.last)

	list.Add(test1Parser1, ctx)
	assert.Equal(t, test1Parser1, list.last.parser)
	assert.Equal(t, test1Parser1, list.currentContinuable.parser)
	assert.False(t, test1Parser1.isClosed)
	assert.Equal(t, 0, len(list.Closed()))

	list.CloseLast(ctx)
	assert.Nil(t, list.currentContinuable)
	assert.True(t, test1Parser1.isClosed)
	assert.Equal(t, 0, len(list.Closed()))

	list.Add(test1Parser2, ctx)
	assert.Equal(t, test1Parser2, list.last.parser)
	assert.Equal(t, test1Parser2, list.currentContinuable.parser)
	assert.False(t, test1Parser2.isClosed)
	assert.Equal(t, 0, len(list.Closed()))

	list.CloseLast(ctx)
	assert.Nil(t, list.currentContinuable)
	assert.True(t, test1Parser2.isClosed)
	assert.Equal(t, 1, len(list.Closed()))
}

func Test_ContinueParserList_CurrentContinuable(t *testing.T) {
	documentContinueParser := NewDocumentContinueParser()
	paragraphContinueParser := NewParagraphContinueParser()
	list := NewContinueParserList(documentContinueParser)
	ctx := NewContext(list)
	ctx.SetCursor("foo", 1)

	assert.Equal(t, documentContinueParser, list.CurrentContinuable())

	list.Add(paragraphContinueParser, ctx)

	assert.Equal(t, paragraphContinueParser, list.CurrentContinuable())
}

func Test_ContinueParserList_Last(t *testing.T) {
	documentContinueParser := NewDocumentContinueParser()
	paragraphContinueParser := NewParagraphContinueParser()
	list := NewContinueParserList(documentContinueParser)
	ctx := NewContext(list)
	ctx.SetCursor("foo", 1)

	assert.Equal(t, documentContinueParser, list.Last())

	list.Add(paragraphContinueParser, ctx)

	assert.Equal(t, paragraphContinueParser, list.Last())
}

func Test_ContinueParserList_pop(t *testing.T) {
	list := NewContinueParserList(NewDocumentContinueParser())
	ctx := NewContext(list)
	ctx.SetCursor("foo", 1)
	test1Parser := newTest1ContinueParser(false)

	list.pop()

	assert.Nil(t, list.last)

	list.Add(test1Parser, ctx)
	list.Add(NewParagraphContinueParser(), ctx)

	list.pop()
	assert.Equal(t, test1Parser, list.last.parser)

	list.pop()
	assert.Nil(t, list.last)
}

const (
	test1 ast.NodeCode = 9991
	test2 ast.NodeCode = 9992
)

type test1ContinueParser struct {
	node                   *ast.Node
	isClosed               bool
	shouldParseInlineNodes bool
}

func newTest1ContinueParser(shouldParseInlineNodes bool) *test1ContinueParser {
	return &test1ContinueParser{
		node:                   ast.NewBlockNode('@', test1),
		shouldParseInlineNodes: shouldParseInlineNodes,
	}
}
func (p *test1ContinueParser) Node() *ast.Node {
	return p.node
}
func (p *test1ContinueParser) IsContainer() bool {
	return true
}
func (p *test1ContinueParser) CanAddLazyContinuationLine() bool {
	return false
}
func (p *test1ContinueParser) ShouldParseInlineNodes() bool {
	return p.shouldParseInlineNodes
}
func (p *test1ContinueParser) Continue(cursor *common.LineCursor, ctx *Context) ContinueType {
	return Continue
}
func (p *test1ContinueParser) AddLine(line string) {
}
func (p *test1ContinueParser) CanAddNode(node *ast.Node) bool {
	return true
}
func (p *test1ContinueParser) Close(ctx *Context) {
	p.isClosed = true
}
func (p *test1ContinueParser) ParseInlineNodes(mainInlineParser inlineparsers.MainInlineParserInterface) {
}

type test2ContinueParser struct {
	node         *ast.Node
	continueType ContinueType
}

func newTest2ContinueParser(continueType ContinueType) *test2ContinueParser {
	return &test2ContinueParser{
		node:         ast.NewBlockNode('$', test2),
		continueType: continueType,
	}
}
func (p *test2ContinueParser) Node() *ast.Node {
	return p.node
}
func (p *test2ContinueParser) IsContainer() bool {
	return true
}
func (p *test2ContinueParser) CanAddLazyContinuationLine() bool {
	return false
}
func (p *test2ContinueParser) ShouldParseInlineNodes() bool {
	return false
}
func (p *test2ContinueParser) Continue(cursor *common.LineCursor, ctx *Context) ContinueType {
	return p.continueType
}
func (p *test2ContinueParser) AddLine(line string) {
}
func (p *test2ContinueParser) CanAddNode(node *ast.Node) bool {
	return true
}
func (p *test2ContinueParser) Close(ctx *Context) {
}
func (p *test2ContinueParser) ParseInlineNodes(mainInlineParser inlineparsers.MainInlineParserInterface) {
}
