package setting

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_NewValidSettingForTesting(t *testing.T) {
	setting := NewValidSettingForTesting()

	assert.Equal(t, "ValidSettingForTesting", setting.Name())
	assert.Nil(t, setting.Validate())
}

func Test_NewInvalidSettingForTesting(t *testing.T) {
	setting := NewInvalidSettingForTesting()

	assert.Equal(t, "InvalidSettingForTesting", setting.Name())
	assert.Equal(t, InvalidSettingForTestingError, setting.Validate())
}
