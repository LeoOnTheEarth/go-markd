package parsers

import (
	"io"
	"iter"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/parsers/blockparsers"
	"github.com/LeoOnTheEarth/go-markd/prioritizedlist"
)

type MainBlockParser struct {
	blockStartParsers           map[rune]*prioritizedlist.PrioritizedList[blockparsers.StartParser]
	codeStartParser             blockparsers.StartParser
	documentContinueParserMaker blockparsers.DocumentContinueParserMaker
	mainInlineParserFactory     *MainInlineParserFactory
}

func NewMainBlockParser(mainInlineParserFactory *MainInlineParserFactory) *MainBlockParser {
	parser := &MainBlockParser{
		blockStartParsers:           map[rune]*prioritizedlist.PrioritizedList[blockparsers.StartParser]{},
		codeStartParser:             blockparsers.NewCodeStartParser(),
		documentContinueParserMaker: &blockparsers.DefaultDocumentContinueParserMaker{},
		mainInlineParserFactory:     mainInlineParserFactory,
	}

	return parser
}

func (p *MainBlockParser) Parse(reader io.Reader) *ast.Node {
	documentContinueParser := p.documentContinueParserMaker.New()
	continueParserList := blockparsers.NewContinueParserList(documentContinueParser)
	ctx := blockparsers.NewContext(continueParserList)
	mainInlineParser := p.mainInlineParserFactory.Make(ctx.LinkReferenceDefinitionMap())

	for index, line := range common.ReadLines(reader) {
		ctx.SetCursor(line, index+1)
		p.parseLine(ctx)
	}

	continueParserList.CloseAll(ctx)

	for _, closedContinueParser := range continueParserList.Closed() {
		closedContinueParser.ParseInlineNodes(mainInlineParser)
	}

	return documentContinueParser.Node()
}

func (p *MainBlockParser) parseLine(ctx *blockparsers.Context) {
	cursor := ctx.Cursor()
	continueParserList := ctx.ContinueParserList()

	if skip := continueParserList.TryContinue(ctx); skip == true {
		return
	}

	hasNewNodes := false
	if cursor.Indent() < 4 || !continueParserList.Last().CanAddLazyContinuationLine() {
		hasNewNodes = p.tryStart(cursor, ctx)
	}

	if !hasNewNodes && !cursor.IsBlank() && continueParserList.Last().CanAddLazyContinuationLine() {
		p.addLine(continueParserList.Last(), cursor)
	} else {
		continueParserList.CloseDiscontinuable(ctx)

		if !continueParserList.CurrentContinuable().IsContainer() {
			p.addLine(continueParserList.CurrentContinuable(), cursor)
		} else if !cursor.IsBlank() {
			cursor.AdvanceToNextMark()
			paragraphContinueParser := blockparsers.NewParagraphContinueParser()
			p.addLine(paragraphContinueParser, cursor)
			continueParserList.Add(paragraphContinueParser, ctx)
		}
	}
}

func (p *MainBlockParser) tryStart(cursor *common.LineCursor, ctx *blockparsers.Context) bool {
	continueParserList := ctx.ContinueParserList()
	currentContinuableParser := continueParserList.CurrentContinuable()
	canStart := currentContinuableParser.IsContainer() || currentContinuableParser.Node().Is(blocknodes.Paragraph)
	hasNewNodes := false

	for canStart {
		canStart = false

		if cursor.IsBlank() {
			break
		}

		for _, startParser := range p.findBlockStartParsers(cursor.Mark()) {
			clonedCursor := cursor.Clone()

			if newContinueParsers := startParser.Start(clonedCursor, ctx); newContinueParsers != nil {
				cursor.Sync(clonedCursor)

				continueParserList.CloseDiscontinuable(ctx)

				for _, continueParser := range newContinueParsers {
					startParser.BeforeAddNode(continueParser, ctx)
					continueParserList.Add(continueParser, ctx)
				}

				canStart = continueParserList.CurrentContinuable().IsContainer()
				hasNewNodes = true
				break
			}
		}
	}

	return hasNewNodes
}

func (p *MainBlockParser) addLine(parser blockparsers.ContinueParser, cursor *common.LineCursor) {
	parser.AddLine(cursor.Tail())
	parser.Node().SetLineNumber(cursor.LineNumber())
}

func (p *MainBlockParser) findBlockStartParsers(mark rune) iter.Seq2[int, blockparsers.StartParser] {
	return func(yield func(index int, parser blockparsers.StartParser) bool) {
		index := 0

		if yield(index, p.codeStartParser) == false {
			return
		}

		index++

		if _, exist := p.blockStartParsers[mark]; exist == true {
			for _, parser := range p.blockStartParsers[mark].Values() {
				if yield(index, parser) == false {
					return
				}

				index++
			}
		}
	}
}

func (p *MainBlockParser) AddStartParser(marks string, parser blockparsers.StartParser, priority int) {
	if parser != nil {
		for _, mark := range marks {
			if _, exist := p.blockStartParsers[mark]; exist == false {
				p.blockStartParsers[mark] = &prioritizedlist.PrioritizedList[blockparsers.StartParser]{}
			}
			p.blockStartParsers[mark].Add(parser, priority)
		}
	}
}

func (p *MainBlockParser) ReplaceCodeStartParser(codeStartParser blockparsers.StartParser) {
	p.codeStartParser = codeStartParser
}

func (p *MainBlockParser) ReplaceDocumentContinueParserMaker(maker blockparsers.DocumentContinueParserMaker) {
	p.documentContinueParserMaker = maker
}
