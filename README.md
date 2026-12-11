Markd
=====

Yet another Markdown parser written in Go.

## Quick Start

```go
package main

import (
	"fmt"
	"github.com/LeoOnTheEarth/go-markd/extensions/gfm"
	"github.com/LeoOnTheEarth/go-markd/setting"
)

func main() {
	c, _ := gfm.NewConvertor([]setting.Setting{})
	fmt.Println(c.ConvertFile("/path/to/filename"))
	fmt.Println(c.ConvertString("## Hello Markd"))
}
```
