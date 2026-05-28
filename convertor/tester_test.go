package convertor

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/setting"

	"github.com/stretchr/testify/assert"
)

func TestConverterTester_Run(t *testing.T) {
	converter, _ := New([]setting.Setting{})
	specs := map[string][]ConverterTestSpec{
		"IndentedCode": {
			{"\tfoobar", "<pre><code>foobar\n</code></pre>\n", 4, "IndentedCode"},
			{"\tfoobar\n\t123456", "<pre><code>foobar\n123456\n</code></pre>\n", 5, "IndentedCode"},
		},
		"Paragraph": {
			{"foobar", "<p>foobar</p>\n", 1, "Paragraph"},
			{"foo\nbar", "<p>foo\nbar</p>\n", 2, "Paragraph"},
			{"foobar", "<p>foobar</p>", 3, "Paragraph"},
		},
	}
	assertEqual := func(expected, actual, message string) bool {
		return expected == actual
	}

	expected := `[IndentedCode] Example: 4 => "\tfoobar"
[IndentedCode] Example: 5 => "\tfoobar\n\t123456"
[Paragraph] Example: 1 => "foobar"
[Paragraph] Example: 2 => "foo\nbar"
[Paragraph] Example: 3 => "foobar"

=== Fail Counts
Section: IndentedCode 0/2
Section: Paragraph 1/3

`
	output := (&ConverterTester{}).Run(assertEqual, specs, converter)

	assert.Equal(t, expected, output)
}
