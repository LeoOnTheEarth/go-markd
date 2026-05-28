package setting

type Setting interface {
	Name() string
	Validate() error
}

type Settings struct {
	all map[string]Setting
}

func NewSettings(list []Setting) (*Settings, error) {
	settings := &Settings{all: map[string]Setting{}}

	if list != nil {
		for _, setting := range list {
			if err := setting.Validate(); err != nil {
				return nil, err
			}
			settings.all[setting.Name()] = setting
		}
	}

	return settings, nil
}

func (s *Settings) Get(name string) Setting {
	if setting, ok := s.all[name]; ok {
		return setting
	}
	return nil
}

func (s *Settings) Add(setting Setting) {
	if err := setting.Validate(); err == nil {
		s.all[setting.Name()] = setting
	}
}
