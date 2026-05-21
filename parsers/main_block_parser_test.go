package parsers

import (
	"fmt"
	"strings"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/parsers/blockparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"

	"github.com/stretchr/testify/assert"
)

func Test_MainBlockParser_Parse(t *testing.T) {
	mainBlockParser := newTestMainBlockParser()
	content := "foobar\n  foo  \n    bar  \n\n    foobar\n\tbar foo\n"
	node := mainBlockParser.Parse(strings.NewReader(content))

	assert.Equal(t, blocknodes.Document, node.Code)
	assert.Equal(t, blocknodes.Paragraph, node.FirstChild.Code)
	assert.Equal(t, inlinenodes.Text, node.FirstChild.FirstChild.Code)
	assert.Equal(t, "foobar\nfoo  \nbar  ", node.FirstChild.FirstChild.Text)
	assert.Equal(t, blocknodes.IndentedCode, node.LastChild.Code)
	assert.Equal(t, "foobar\nbar foo", node.LastChild.Text)
}

func Test_MainBlockParser_parseLine(t *testing.T) {
	mainBlockParser := newTestMainBlockParser()
	ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(mainBlockParser.documentContinueParserMaker.New()))

	continueParser1 := newTestContinueParser1(blockparsers.Close)
	startParser1 := &testStartParser1{startResult: []blockparsers.ContinueParser{continueParser1}, beforeAddNodeChecked: true}
	mainBlockParser.AddStartParser("@", startParser1, 100)

	ctx.SetCursor("  foobar  ", 1)
	mainBlockParser.parseLine(ctx)

	assert.Equal(t, blocknodes.Paragraph, ctx.ContinueParserList().Last().Node().Code)
	assert.Equal(t, "foobar  ", ctx.ContinueParserList().Last().(*blockparsers.ParagraphContinueParser).InlineContent())

	ctx.SetCursor("  foo  ", 2)
	mainBlockParser.parseLine(ctx)

	assert.Equal(t, blocknodes.Paragraph, ctx.ContinueParserList().Last().Node().Code)
	assert.Equal(t, "foobar  \nfoo  ", ctx.ContinueParserList().Last().(*blockparsers.ParagraphContinueParser).InlineContent())

	// test CanAddLazyContinuationLine
	ctx.SetCursor("    bar  ", 3)
	mainBlockParser.parseLine(ctx)

	assert.Equal(t, blocknodes.Paragraph, ctx.ContinueParserList().Last().Node().Code)
	assert.Equal(t, "foobar  \nfoo  \nbar  ", ctx.ContinueParserList().Last().(*blockparsers.ParagraphContinueParser).InlineContent())

	// discontinue paragraph
	ctx.SetCursor("   ", 4)
	mainBlockParser.parseLine(ctx)

	assert.Equal(t, blocknodes.Document, ctx.ContinueParserList().Last().Node().Code)

	// test skip line (`Close` continue type) #1
	ctx.SetCursor("@baz", 5)
	mainBlockParser.parseLine(ctx)

	assert.Equal(t, blocknodes.Paragraph, ctx.ContinueParserList().Last().Node().Code)
	assert.Equal(t, continueParser1, ctx.ContinueParserList().Last())

	// test skip line (`Close` continue type) #2
	ctx.SetCursor("   ", 6)
	mainBlockParser.parseLine(ctx)

	assert.Equal(t, blocknodes.Document, ctx.ContinueParserList().Last().Node().Code)
}

func Test_MainBlockParser_tryStart(t *testing.T) {
	continueParser := newTestContinueParser1(blockparsers.Continue)
	startResult := []blockparsers.ContinueParser{continueParser}
	cases := []struct {
		content            string
		startResult1       []blockparsers.ContinueParser
		startResult2       []blockparsers.ContinueParser
		lastContinueParser blockparsers.ContinueParser
		hasNewNodes        bool
		newCursorIndex     int
	}{
		{"# Foobar", startResult, nil, continueParser, true, 8},
		{"# Foobar", nil, startResult, continueParser, true, 8},
		{"# Foobar", nil, nil, nil, false, 0},
	}

	for index, c := range cases {
		message := fmt.Sprintf("case[%d] %q", index, c.content)
		mainBlockParser := newTestMainBlockParser()
		documentContinueParser := mainBlockParser.documentContinueParserMaker.New()
		lastContinueParser := documentContinueParser
		ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(documentContinueParser))
		cursor := ctx.SetCursor(c.content, 1)

		mainBlockParser.AddStartParser("#", &testStartParser1{c.startResult1, c.newCursorIndex, true}, 100)
		mainBlockParser.AddStartParser("@#", &testStartParser2{c.startResult2, c.newCursorIndex, true}, 200)

		if c.lastContinueParser != nil {
			lastContinueParser = c.lastContinueParser
		}

		hasNewNodes := mainBlockParser.tryStart(cursor, ctx)

		assert.Equal(t, c.hasNewNodes, hasNewNodes, message)
		assert.Equal(t, lastContinueParser, ctx.ContinueParserList().Last())
		assert.Equal(t, c.newCursorIndex, cursor.Index())
	}
}
func Test_MainBlockParser_tryStart_WithBlankLine(t *testing.T) {
	for _, hasParagraph := range []bool{true, false} {
		mainBlockParser := newTestMainBlockParser()
		documentContinueParser := mainBlockParser.documentContinueParserMaker.New()
		paragraphContinueParser := blockparsers.NewParagraphContinueParser()
		lastContinueParser := documentContinueParser
		ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(documentContinueParser))
		cursor := ctx.SetCursor("    ", 1)

		if hasParagraph {
			lastContinueParser = paragraphContinueParser
			ctx.ContinueParserList().Add(paragraphContinueParser, ctx)
		}

		hasNewNodes := mainBlockParser.tryStart(cursor, ctx)

		assert.False(t, hasNewNodes)
		assert.Equal(t, lastContinueParser, ctx.ContinueParserList().Last())
		assert.Equal(t, 0, cursor.Index())
	}
}

func Test_MainBlockParser_tryStart_WithStartParserNotFound(t *testing.T) {
	for _, hasParagraph := range []bool{true, false} {
		mainBlockParser := newTestMainBlockParser()
		documentContinueParser := mainBlockParser.documentContinueParserMaker.New()
		paragraphContinueParser := blockparsers.NewParagraphContinueParser()
		lastContinueParser := documentContinueParser
		ctx := blockparsers.NewContext(blockparsers.NewContinueParserList(documentContinueParser))
		cursor := ctx.SetCursor("foobar", 1)

		if hasParagraph {
			lastContinueParser = paragraphContinueParser
			ctx.ContinueParserList().Add(paragraphContinueParser, ctx)
		}

		hasNewNodes := mainBlockParser.tryStart(cursor, ctx)

		assert.False(t, hasNewNodes)
		assert.Equal(t, lastContinueParser, ctx.ContinueParserList().Last())
		assert.Equal(t, 0, cursor.Index())
	}
}

func Test_MainBlockParser_addLine(t *testing.T) {
	mainBlockParser := newTestMainBlockParser()
	continueParser := newTestContinueParser1(blockparsers.Continue)
	line := "foobar"
	cursor := common.NewLineCursor(line, 1)

	mainBlockParser.addLine(continueParser, cursor)

	assert.Equal(t, line, continueParser.lines[0])
	assert.Equal(t, 1, continueParser.Node().StartLineNumber)
	assert.Equal(t, 1, continueParser.Node().EndLineNumber)
}

func Test_MainBlockParser_findBlockStartParsers(t *testing.T) {
	var index int
	var parser blockparsers.StartParser

	mainBlockParser := newTestMainBlockParser()
	startParser1 := &testStartParser1{}
	startParser2 := &testStartParser2{}

	mainBlockParser.AddStartParser("#", startParser1, 100)
	mainBlockParser.AddStartParser("#@", startParser2, 200)

	cases := map[rune][]blockparsers.StartParser{
		'#': {mainBlockParser.codeStartParser, startParser2, startParser1},
		'@': {mainBlockParser.codeStartParser, startParser2},
		'!': {mainBlockParser.codeStartParser},
	}

	for mark, parsers := range cases {
		for expectedIndex, expectedParser := range parsers {
			for index, parser = range mainBlockParser.findBlockStartParsers(mark) {
				if index == expectedIndex {
					assert.Equal(t, expectedParser, parser)
					break
				}
			}
		}
	}
}

func Test_MainBlockParser_AddStartParser(t *testing.T) {
	mainBlockParser := newTestMainBlockParser()
	startParser1 := &testStartParser1{}
	startParser2 := &testStartParser2{}

	mainBlockParser.AddStartParser("#", startParser1, 100)
	mainBlockParser.AddStartParser("#@", startParser2, 200)
	mainBlockParser.AddStartParser("@!", nil, 0)

	cases := []struct {
		mark    rune
		parsers []blockparsers.StartParser
		ok      bool
	}{
		{'#', []blockparsers.StartParser{startParser2, startParser1}, true},
		{'@', []blockparsers.StartParser{startParser2}, true},
		{'!', []blockparsers.StartParser{}, false},
	}

	for _, c := range cases {
		_, ok := mainBlockParser.blockStartParsers[c.mark]
		assert.Equal(t, c.ok, ok)

		if c.ok {
			count := 0
			for i, parser := range mainBlockParser.blockStartParsers[c.mark].Values() {
				assert.Equal(t, c.parsers[i], parser)
				count++
			}
			assert.Equal(t, len(c.parsers), count)
		}
	}
}

func Test_MainBlockParser_ReplaceCodeStartParser(t *testing.T) {
	mainBlockParser := newTestMainBlockParser()
	newCodeBlockParser := blockparsers.NewCodeStartParser()

	mainBlockParser.ReplaceCodeStartParser(newCodeBlockParser)

	assert.Equal(t, newCodeBlockParser, mainBlockParser.codeStartParser)
}

func Test_MainBlockParser_ReplaceDocumentContinueParserMaker(t *testing.T) {
	mainBlockParser := newTestMainBlockParser()
	newDocumentContinueParserMaker := &blockparsers.DefaultDocumentContinueParserMaker{}

	mainBlockParser.ReplaceDocumentContinueParserMaker(newDocumentContinueParserMaker)

	assert.Equal(t, newDocumentContinueParserMaker, mainBlockParser.documentContinueParserMaker)
}

func newTestMainBlockParser() *MainBlockParser {
	return NewMainBlockParser(
		NewMainInlineParserFactory(NewMainDelimiterParser(), inlineparsers.NewInlineParserProvider()),
	)
}

type testStartParser1 struct {
	startResult          []blockparsers.ContinueParser
	newCursorIndex       int
	beforeAddNodeChecked bool
}

func (p *testStartParser1) Start(cursor *common.LineCursor, ctx *blockparsers.Context) []blockparsers.ContinueParser {
	cursor.AdvanceTo(p.newCursorIndex)

	return p.startResult
}
func (p *testStartParser1) BeforeAddNode(continueParser blockparsers.ContinueParser, ctx *blockparsers.Context) {
	p.beforeAddNodeChecked = true
}

type testStartParser2 struct {
	startResult          []blockparsers.ContinueParser
	newCursorIndex       int
	beforeAddNodeChecked bool
}

func (p *testStartParser2) Start(cursor *common.LineCursor, ctx *blockparsers.Context) []blockparsers.ContinueParser {
	cursor.AdvanceTo(p.newCursorIndex)

	return p.startResult
}
func (p *testStartParser2) BeforeAddNode(continueParser blockparsers.ContinueParser, ctx *blockparsers.Context) {
	p.beforeAddNodeChecked = true
}

type testContinueParser1 struct {
	node         *ast.Node
	continueType blockparsers.ContinueType
	lines        []string
}

func newTestContinueParser1(continueType blockparsers.ContinueType) *testContinueParser1 {
	return &testContinueParser1{
		node:         ast.NewBlockNode('@', blocknodes.Paragraph),
		continueType: continueType,
		lines:        []string{},
	}
}

func (p *testContinueParser1) Node() *ast.Node {
	return p.node
}

func (p *testContinueParser1) IsContainer() bool {
	return false
}

func (p *testContinueParser1) CanAddLazyContinuationLine() bool {
	return false
}

func (p *testContinueParser1) ShouldParseInlineNodes() bool {
	return true
}

func (p *testContinueParser1) Continue(cursor *common.LineCursor, ctx *blockparsers.Context) blockparsers.ContinueType {
	return p.continueType
}

func (p *testContinueParser1) AddLine(line string) {
	p.lines = append(p.lines, line)
}

func (p *testContinueParser1) CanAddNode(node *ast.Node) bool {
	return false
}

func (p *testContinueParser1) Close(ctx *blockparsers.Context) {
}

func (p *testContinueParser1) ParseInlineNodes(mainInlineParser inlineparsers.MainInlineParserInterface) {
}
