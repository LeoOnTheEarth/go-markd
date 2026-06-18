package gfm

import (
	"github.com/LeoOnTheEarth/go-markd/convertor"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/settings"
	"github.com/LeoOnTheEarth/go-markd/extensions/gfm/gfmblocknodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/gfm/gfmblockparsers"
	"github.com/LeoOnTheEarth/go-markd/extensions/gfm/gfmblockrenderers"
	"github.com/LeoOnTheEarth/go-markd/extensions/gfm/gfmdelimiterparsers"
	"github.com/LeoOnTheEarth/go-markd/extensions/gfm/gfminlinenodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/gfm/gfminlineparsers"
	"github.com/LeoOnTheEarth/go-markd/extensions/gfm/gfminlinerenderers"
)

type Extension struct {
}

func (e *Extension) Load(env convertor.EnvironmentBuilderInterface) {
	env.AddNodeNames(gfmblocknodes.Names())
	env.AddNodeNames(gfminlinenodes.Names())

	env.AddBlockStartParser("|:-", gfmblockparsers.NewTableStartParser(), 0)

	env.AddRenderer(gfmblocknodes.Table, gfmblockrenderers.NewTableRenderer(env.MainRenderer()))

	env.AddInlineParser("~", gfminlineparsers.NewStrikethroughParser(), 0)
	env.AddInlineParser("wh@xm", gfminlineparsers.NewAutoLinkParser(), 0)
	env.AddInlineParser("[", gfminlineparsers.NewTaskListItemParser(), 10)

	env.AddDelimiterParser("~", gfmdelimiterparsers.NewStrikethroughDelimiterParser())

	env.AddRenderer(gfminlinenodes.Strikethrough, gfminlinerenderers.NewStrikethroughRenderer(env.MainRenderer()))
	env.AddRenderer(gfminlinenodes.TaskListItem, gfminlinerenderers.NewTaskListItemRenderer())

	e.EnsureHtmlTagFilterSetting(env)
}

func (e *Extension) EnsureHtmlTagFilterSetting(env convertor.EnvironmentBuilderInterface) (setting *settings.HtmlTagFilterSetting) {
	s := env.Setting(settings.NameHtmlTagFilterSetting)

	if s == nil {
		setting = settings.NewHtmlTagFilterSetting()
		env.AddSetting(setting)
	} else {
		setting = s.(*settings.HtmlTagFilterSetting)
	}

	setting.Add("title")
	setting.Add("textarea")
	setting.Add("style")
	setting.Add("xmp")
	setting.Add("iframe")
	setting.Add("noembed")
	setting.Add("noframes")
	setting.Add("script")
	setting.Add("plaintext")

	return setting
}
