package commonmark

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/convertor"
	"github.com/LeoOnTheEarth/go-markd/setting"

	"github.com/stretchr/testify/assert"
)

func Test_Extension_GetHtmlTagFilterSetting(t *testing.T) {
	env, _ := convertor.NewEnvironment([]setting.Setting{})
	extension := &Extension{}

	assert.NotNil(t, extension.GetHtmlTagFilterSetting(env))
	assert.NotNil(t, extension.GetHtmlTagFilterSetting(env))
}
