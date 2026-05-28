package setting

import "errors"

type ValidSettingForTesting struct{}

func (t *ValidSettingForTesting) Name() string {
	return "ValidSettingForTesting"
}
func (t *ValidSettingForTesting) Validate() error {
	return nil
}

var InvalidSettingForTestingError = errors.New("InvalidSettingForTestingError")

type InvalidSettingForTesting struct{}

func (t *InvalidSettingForTesting) Name() string {
	return "InvalidSettingForTesting"
}
func (t *InvalidSettingForTesting) Validate() error {
	return InvalidSettingForTestingError
}

func NewValidSettingForTesting() Setting {
	return &ValidSettingForTesting{}
}

func NewInvalidSettingForTesting() Setting {
	return &InvalidSettingForTesting{}
}
