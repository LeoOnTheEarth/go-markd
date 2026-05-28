package setting

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_NewSettings(t *testing.T) {
	c, err := NewSettings([]Setting{&testSetting1{}})

	assert.NotNil(t, c)
	assert.Nil(t, err)
}

func Test_NewSettings_WithError(t *testing.T) {
	c, err := NewSettings([]Setting{&testSetting2{}})

	assert.Nil(t, c)
	assert.Equal(t, testSettingError2, err)
}

func Test_Get(t *testing.T) {
	t1 := &testSetting1{}
	t3 := &testSetting3{}
	c, _ := NewSettings([]Setting{t1, t3})

	assert.Equal(t, t1, c.Get("test1"))
	assert.Nil(t, c.Get("test2"))
	assert.Equal(t, t3, c.Get("test3"))
}

func Test_Add(t *testing.T) {
	t1 := &testSetting1{}
	t3 := &testSetting3{}
	c, _ := NewSettings([]Setting{})

	c.Add(t1)
	c.Add(t3)

	assert.Equal(t, t1, c.Get("test1"))
	assert.Nil(t, c.Get("test2"))
	assert.Equal(t, t3, c.Get("test3"))
}

type testSetting1 struct {
}

func (t *testSetting1) Name() string {
	return "test1"
}
func (t *testSetting1) Validate() error {
	return nil
}

var testSettingError2 = errors.New("testSettingError2")

type testSetting2 struct {
}

func (t *testSetting2) Name() string {
	return "test2"
}
func (t *testSetting2) Validate() error {
	return testSettingError2
}

type testSetting3 struct {
}

func (t *testSetting3) Name() string {
	return "test3"
}
func (t *testSetting3) Validate() error {
	return nil
}
