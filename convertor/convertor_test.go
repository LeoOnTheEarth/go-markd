package convertor

import (
	"path/filepath"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/setting"

	"github.com/stretchr/testify/assert"
)

func Test_New(t *testing.T) {
	c, err := New([]setting.Setting{setting.NewValidSettingForTesting()})

	assert.NotNil(t, c)
	assert.Nil(t, err)
}

func Test_New_WithError(t *testing.T) {
	c, err := New([]setting.Setting{setting.NewInvalidSettingForTesting()})

	assert.Nil(t, c)
	assert.Equal(t, setting.InvalidSettingForTestingError, err)
}

func Test_LoadExtension(t *testing.T) {
	c, _ := New([]setting.Setting{setting.NewValidSettingForTesting()})
	e := &testExtension{}
	c.LoadExtension(e)

	assert.True(t, e.loaded)
}

func Test_ConvertString(t *testing.T) {
	c, _ := New([]setting.Setting{})
	n := c.ConvertString("Hello World\n")

	assert.Equal(t, "<p>Hello World</p>\n", n.String())
}

func Test_ConvertFile(t *testing.T) {
	c, _ := New([]setting.Setting{})
	path, _ := filepath.Abs("convertor_test_file.md")
	n := c.ConvertFile(path)

	assert.Equal(t, "<p>Hello World</p>\n", n.String())
}

func Test_ConvertFile_WithInvalidFilePath(t *testing.T) {
	assert.Panics(t, func() {
		c, _ := New([]setting.Setting{})
		path, _ := filepath.Abs("convertor_test_file_not_found.md")
		c.ConvertFile(path)
	})
}

type testExtension struct {
	loaded bool
}

func (e *testExtension) Load(env EnvironmentBuilderInterface) {
	e.loaded = true
}
