package commonmark

import (
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/convertor"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblockparsers"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblockrenderers"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkdelimiterparsers"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkdelimiters"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlineparsers"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinerenderers"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/settings"
	"github.com/LeoOnTheEarth/go-markd/renderers/blockrenderers"
)

type Extension struct {
}

func (e *Extension) Load(env convertor.EnvironmentBuilderInterface) {
	htmlTagFilterSetting := e.GetHtmlTagFilterSetting(env)

	env.AddNodeNames(cmkblocknodes.Names())
	env.AddNodeNames(cmkinlinenodes.Names())
	env.AddNodeNames(cmkdelimiters.Names())

	env.AddBlockStartParser("-_*", cmkblockparsers.NewThematicBreakStartParser(), 0)
	env.AddBlockStartParser("#", cmkblockparsers.NewAtxHeadingStartParser(), 0)
	env.AddBlockStartParser("=-", cmkblockparsers.NewSetextHeadingStartParser(), 10)
	env.AddBlockStartParser("`~", cmkblockparsers.NewFencedCodeStartParser(), 0)
	env.AddBlockStartParser("<", cmkblockparsers.NewHtmlStartParser(htmlTagFilterSetting), 0)
	env.AddBlockStartParser(">", cmkblockparsers.NewBlockquoteStartParser(), 0)
	env.AddBlockStartParser("-+*01234566789", cmkblockparsers.NewListStartParser(), 0)

	env.AddRenderer(cmkblocknodes.ThematicBreak, cmkblockrenderers.NewThematicBreakRenderer())
	env.AddRenderer(cmkblocknodes.Heading, cmkblockrenderers.NewHeadingRenderer(env.MainRenderer()))
	env.AddRenderer(cmkblocknodes.FencedCode, cmkblockrenderers.NewFencedCodeRenderer())
	env.AddRenderer(cmkblocknodes.HTML, cmkblockrenderers.NewHtmlRenderer())
	env.AddRenderer(cmkblocknodes.BlockQuote, cmkblockrenderers.NewBlockQuoteRenderer(env.MainRenderer()))
	env.AddRenderer(cmkblocknodes.List, cmkblockrenderers.NewListRenderer(env.MainRenderer()))

	env.AddInlineParser("`", cmkinlineparsers.NewCodeSpanParser(), 0)
	env.AddInlineParser("*_", cmkinlineparsers.NewEmphasisParser(), 0)
	env.AddInlineParser("[]", cmkinlineparsers.NewLinkParser(env.MainDelimiterParser()), 0)
	env.AddInlineParser("!]", cmkinlineparsers.NewImageParser(env.MainDelimiterParser()), 0)
	env.AddInlineParser("<", cmkinlineparsers.NewAutoLinkParser(), 0)
	env.AddInlineParser("<", cmkinlineparsers.NewRawHtmlParser(htmlTagFilterSetting), 0)
	env.AddInlineParser(" ", cmkinlineparsers.NewHardLineBreakParser(), 0)
	env.AddInlineParser("\n", cmkinlineparsers.NewSoftLineBreakParser(), 0)
	env.AddInlineParser(`\`, cmkinlineparsers.NewBackslashEscapeParser(), 0)
	env.AddInlineParser("&", cmkinlineparsers.NewHtmlEntityParser(), 0)

	env.AddDelimiterParser("*_", cmkdelimiterparsers.NewEmphasisDelimiterParser())

	env.AddRenderer(cmkinlinenodes.CodeSpan, cmkinlinerenderers.NewCodeSpanRenderer())
	env.AddRenderer(cmkinlinenodes.Emphasis, cmkinlinerenderers.NewEmphasisRenderer(env.MainRenderer()))
	env.AddRenderer(cmkinlinenodes.Strong, cmkinlinerenderers.NewStrongRenderer(env.MainRenderer()))
	env.AddRenderer(cmkinlinenodes.Link, cmkinlinerenderers.NewLinkRenderer(env.MainRenderer()))
	env.AddRenderer(cmkinlinenodes.Image, cmkinlinerenderers.NewImageRenderer())
	env.AddRenderer(cmkinlinenodes.RawHTML, cmkinlinerenderers.NewRawHtmlRenderer())
	env.AddRenderer(cmkinlinenodes.HardLineBreak, cmkinlinerenderers.NewHardLineBreakRenderer())
	env.AddRenderer(cmkinlinenodes.SoftLineBreak, cmkinlinerenderers.NewSoftLineBreakRenderer())

	env.AddRenderer(blocknodes.Paragraph, blockrenderers.NewParagraphRenderer(env.MainRenderer(), &cmkblockparsers.CommonMarkRenderParagraphTagDecisionMaker{}))
}

func (e *Extension) GetHtmlTagFilterSetting(env convertor.EnvironmentBuilderInterface) *settings.HtmlTagFilterSetting {
	s := env.Setting(settings.NameHtmlTagFilterSetting)

	if s == nil {
		setting := settings.NewHtmlTagFilterSetting()
		env.AddSetting(setting)

		return setting
	}

	return s.(*settings.HtmlTagFilterSetting)
}
