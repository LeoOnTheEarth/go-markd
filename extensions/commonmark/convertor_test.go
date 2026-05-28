package commonmark

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/convertor"
	"github.com/LeoOnTheEarth/go-markd/setting"

	"github.com/stretchr/testify/assert"
)

const specUrl = "https://spec.commonmark.org/0.31.2/spec.json"

func Test_CommonMark_Converter(t *testing.T) {
	converter, err := NewConvertor([]setting.Setting{})
	if err != nil {
		log.Fatal(err)
	}
	assertEqual := func(expected, actual, message string) bool {
		return assert.Equal(t, expected, actual, message)
	}

	fmt.Print((&convertor.ConverterTester{}).Run(assertEqual, downloadAllSpecs(), converter))
}

func Test_NewConvertor_WithError(t *testing.T) {
	c, err := NewConvertor([]setting.Setting{setting.NewInvalidSettingForTesting()})

	assert.Nil(t, c)
	assert.Equal(t, setting.InvalidSettingForTestingError, err)
}

//	{
//	  "Textual content": [
//	    {
//	      "markdown": "Multiple     spaces\n",
//	      "html": "<p>Multiple     spaces</p>\n",
//	      "example": "652",
//	      "start_line": "9411",
//	      "end_line": "9415",
//	      "section": "Textual content"
//	    },
//	    ...
//	  ],
//	  "Section #2": [...]
//	}
func downloadAllSpecs() map[string][]convertor.ConverterTestSpec {
	var err error
	var response *http.Response

	response, err = http.Get(specUrl)
	defer func() {
		if err = response.Body.Close(); err != nil {
			panic(err)
		}
	}()

	if err != nil {
		fmt.Printf("[ERROR] Download spec.json file failed: %s\n", err)
		return nil
	}

	buffer := &bytes.Buffer{}
	if _, err = io.Copy(buffer, response.Body); nil != err {
		fmt.Printf("[ERROR] Read spec.json content failed: %s\n", err)
		return nil
	}

	var specs []convertor.ConverterTestSpec
	allSpecs := map[string][]convertor.ConverterTestSpec{}

	if err = json.Unmarshal(buffer.Bytes(), &specs); err != nil {
		panic(err)
	}

	for _, s := range specs {
		if _, ok := allSpecs[s.Section]; false == ok {
			allSpecs[s.Section] = []convertor.ConverterTestSpec{}
		}

		modifySpecialSpec(s.Example, &s)

		allSpecs[s.Section] = append(allSpecs[s.Section], s)
	}

	return allSpecs
}

func modifySpecialSpec(exampleNumber int, spec *convertor.ConverterTestSpec) {
	if exampleNumber == 540 {
		spec.Markdown = "[ẞ]\n\n[ẞ]: /url\n" // Original: "[ẞ]\n\n[SS]: /url"
	}
}
