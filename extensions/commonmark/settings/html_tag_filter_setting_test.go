package settings

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_NewHtmlTagFilterSetting(t *testing.T) {
	setting := NewHtmlTagFilterSetting()

	assert.Equal(t, NameHtmlTagFilterSetting, setting.Name())
	assert.Nil(t, setting.Validate())
}

func Test_HtmlTagFilterSetting_IsFiltered(t *testing.T) {
	setting := NewHtmlTagFilterSetting()
	setting.Add("script")
	setting.Add("textarea")

	assert.True(t, setting.IsFiltered("script"))
	assert.True(t, setting.IsFiltered("SCRIPT"))
	assert.True(t, setting.IsFiltered("textarea"))
	assert.True(t, setting.IsFiltered("TEXTAREA"))
	assert.False(t, setting.IsFiltered("div"))
	assert.False(t, setting.IsFiltered("strong"))

	setting.Remove("script")

	assert.False(t, setting.IsFiltered("script"))
	assert.False(t, setting.IsFiltered("SCRIPT"))
	assert.True(t, setting.IsFiltered("textarea"))
	assert.True(t, setting.IsFiltered("TEXTAREA"))
	assert.False(t, setting.IsFiltered("div"))
	assert.False(t, setting.IsFiltered("strong"))
}

func Test_HtmlTagFilterSetting_normalizeTagName(t *testing.T) {
	setting := NewHtmlTagFilterSetting()

	assert.Equal(t, "script", setting.normalizeTagName("script"))
	assert.Equal(t, "script", setting.normalizeTagName("SCRIPT"))
	assert.Equal(t, "script", setting.normalizeTagName("ScRiPt"))
	assert.Equal(t, "textarea", setting.normalizeTagName("textarea"))
	assert.Equal(t, "textarea", setting.normalizeTagName("TEXTarea"))
	assert.Equal(t, "textarea", setting.normalizeTagName("textAREA"))
	assert.Equal(t, "textarea", setting.normalizeTagName("TEXTAREA"))
}
