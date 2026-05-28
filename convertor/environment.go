package convertor

import (
	"io"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/parsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/blockparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/delimiterparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
	"github.com/LeoOnTheEarth/go-markd/renderers"
	"github.com/LeoOnTheEarth/go-markd/renderers/blockrenderers"
	"github.com/LeoOnTheEarth/go-markd/renderers/inlinerenderers"
	"github.com/LeoOnTheEarth/go-markd/setting"
)

type Environment struct {
	settings             *setting.Settings
	mainBlockParser      *parsers.MainBlockParser
	inlineParserProvider *inlineparsers.InlineParserProvider
	mainDelimiterParser  *parsers.MainDelimiterParser
	mainRenderer         *renderers.MainRenderer
	nameProvider         *ast.NodeNameProvider
	dumper               *ast.Dumper
}

type EnvironmentInterface interface {
	Parse(reader io.Reader) *ast.Node
	Render(node *ast.Node) string
	Dump(node *ast.Node) string
}

type EnvironmentBuilderInterface interface {
	Setting(name string) setting.Setting
	AddSetting(s setting.Setting)
	MainDelimiterParser() *parsers.MainDelimiterParser
	MainRenderer() *renderers.MainRenderer
	AddBlockStartParser(marks string, parser blockparsers.StartParser, priority int)
	ReplaceCodeStartParser(codeStartParser blockparsers.StartParser)
	ReplaceDocumentContinueParserMaker(maker blockparsers.DocumentContinueParserMaker)
	AddInlineParser(marks string, parser inlineparsers.InlineParser, priority int)
	AddDelimiterParser(marks string, parser delimiterparsers.DelimiterParser)
	AddRenderer(nodeCode ast.NodeCode, renderer renderers.NodeRenderer)
	AddNodeNames(names map[ast.NodeCode]string)
	AddNodeDumper(code ast.NodeCode, dumper ast.NodeDumper)
}

func NewEnvironment(settings []setting.Setting) (environment *Environment, err error) {
	environment = &Environment{}

	if environment.settings, err = setting.NewSettings(settings); err != nil {
		return nil, err
	}

	environment.mainDelimiterParser = parsers.NewMainDelimiterParser()
	environment.inlineParserProvider = inlineparsers.NewInlineParserProvider()
	environment.mainBlockParser = parsers.NewMainBlockParser(
		parsers.NewMainInlineParserFactory(environment.mainDelimiterParser, environment.inlineParserProvider),
	)
	environment.mainRenderer = renderers.NewMainRenderer()
	environment.nameProvider = ast.NewNodeNameProvider()
	environment.dumper = ast.NewDumper(environment.nameProvider)

	environment.AddNodeNames(blocknodes.Names())
	environment.AddNodeNames(inlinenodes.Names())

	environment.AddRenderer(blocknodes.Document, blockrenderers.NewDocumentRenderer(environment.mainRenderer))
	environment.AddRenderer(blocknodes.Paragraph, blockrenderers.NewParagraphRenderer(environment.mainRenderer, nil))
	environment.AddRenderer(blocknodes.IndentedCode, blockrenderers.NewIndentedCodeRenderer())
	environment.AddRenderer(inlinenodes.Text, inlinerenderers.NewTextRenderer())

	return environment, nil
}

func (e *Environment) Parse(reader io.Reader) *ast.Node {
	return e.mainBlockParser.Parse(reader)
}

func (e *Environment) Render(node *ast.Node) string {
	return e.mainRenderer.Render(node)
}

func (e *Environment) Dump(node *ast.Node) string {
	return e.dumper.DumpNode(node)
}

func (e *Environment) Setting(name string) setting.Setting {
	return e.settings.Get(name)
}

func (e *Environment) AddSetting(s setting.Setting) {
	e.settings.Add(s)
}

func (e *Environment) MainDelimiterParser() *parsers.MainDelimiterParser {
	return e.mainDelimiterParser
}

func (e *Environment) MainRenderer() *renderers.MainRenderer {
	return e.mainRenderer
}

func (e *Environment) Dumper() *ast.Dumper {
	return e.dumper
}

func (e *Environment) AddBlockStartParser(marks string, parser blockparsers.StartParser, priority int) {
	e.mainBlockParser.AddStartParser(marks, parser, priority)
}

func (e *Environment) ReplaceCodeStartParser(codeStartParser blockparsers.StartParser) {
	e.mainBlockParser.ReplaceCodeStartParser(codeStartParser)
}

func (e *Environment) ReplaceDocumentContinueParserMaker(maker blockparsers.DocumentContinueParserMaker) {
	e.mainBlockParser.ReplaceDocumentContinueParserMaker(maker)
}

func (e *Environment) AddInlineParser(marks string, parser inlineparsers.InlineParser, priority int) {
	e.inlineParserProvider.Add(marks, parser, priority)
}

func (e *Environment) AddDelimiterParser(marks string, parser delimiterparsers.DelimiterParser) {
	e.mainDelimiterParser.Add(marks, parser)
}

func (e *Environment) AddRenderer(code ast.NodeCode, renderer renderers.NodeRenderer) {
	e.mainRenderer.Add(code, renderer)
}

func (e *Environment) AddNodeNames(names map[ast.NodeCode]string) {
	e.nameProvider.Add(names)
}

func (e *Environment) AddNodeDumper(code ast.NodeCode, dumper ast.NodeDumper) {
	e.dumper.Add(code, dumper)
}
