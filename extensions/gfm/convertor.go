package gfm

import (
	"github.com/LeoOnTheEarth/go-markd/convertor"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark"
	"github.com/LeoOnTheEarth/go-markd/setting"
)

func NewConvertor(settings []setting.Setting) (*convertor.Convertor, error) {
	c, err := convertor.New(settings)

	if err != nil {
		return nil, err
	}

	c.LoadExtension(&commonmark.Extension{})
	c.LoadExtension(&Extension{})

	return c, nil
}
