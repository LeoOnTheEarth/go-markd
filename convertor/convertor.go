package convertor

import (
	"io"
	"os"
	"strings"

	"github.com/LeoOnTheEarth/go-markd/renderers"
	"github.com/LeoOnTheEarth/go-markd/setting"
)

type Convertor struct {
	environment *Environment
}

func New(settings []setting.Setting) (convertor *Convertor, err error) {
	var environment *Environment

	if environment, err = NewEnvironment(settings); err != nil {
		return nil, err
	}

	convertor = &Convertor{
		environment: environment,
	}

	return convertor, nil
}

func (c *Convertor) LoadExtension(extension Extension) {
	extension.Load(c.environment)
}

func (c *Convertor) ConvertString(content string) *renderers.RenderableNode {
	return c.Convert(strings.NewReader(content))
}

func (c *Convertor) ConvertFile(filepath string) *renderers.RenderableNode {
	f, err := os.Open(filepath)

	defer func() {
		if err2 := f.Close(); err2 != nil {
			panic(err2)
		}
	}()

	if err != nil {
		panic(err)
	}

	return c.Convert(f)
}

func (c *Convertor) Convert(reader io.Reader) *renderers.RenderableNode {
	node := c.environment.Parse(reader)

	return renderers.NewRenderableNode(node, c.environment, c.environment.Dump)
}
