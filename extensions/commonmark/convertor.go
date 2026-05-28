package commonmark

import (
	"github.com/LeoOnTheEarth/go-markd/convertor"
	"github.com/LeoOnTheEarth/go-markd/setting"
)

func NewConvertor(settings []setting.Setting) (*convertor.Convertor, error) {
	c, err := convertor.New(settings)

	if err != nil {
		return nil, err
	}

	c.LoadExtension(&Extension{})

	return c, nil
}
