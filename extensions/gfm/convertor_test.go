package gfm

import (
	"fmt"
	"log"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/convertor"
	"github.com/LeoOnTheEarth/go-markd/setting"

	"github.com/stretchr/testify/assert"
)

func Test_GFM_Converter(t *testing.T) {
	converter, err := NewConvertor([]setting.Setting{})
	if err != nil {
		log.Fatal(err)
	}
	assertEqual := func(expected, actual, message string) bool {
		return assert.Equal(t, expected, actual, message)
	}

	fmt.Print((&convertor.ConverterTester{}).Run(assertEqual, testSpecs(), converter))
}

func Test_NewConvertor_WithError(t *testing.T) {
	c, err := NewConvertor([]setting.Setting{setting.NewInvalidSettingForTesting()})

	assert.Nil(t, c)
	assert.Equal(t, setting.InvalidSettingForTestingError, err)
}

func testSpecs() map[string][]convertor.ConverterTestSpec {
	return map[string][]convertor.ConverterTestSpec{
		"Table": {
			{
				`| foo | bar |
| --- | --- |
| baz | bim |`,
				`<table>
<thead>
<tr>
<th>foo</th>
<th>bar</th>
</tr>
</thead>
<tbody>
<tr>
<td>baz</td>
<td>bim</td>
</tr>
</tbody>
</table>
`,
				198,
				"Table",
			},
			{
				`| abc | defghi |
:-: | -----------:
bar | baz`,
				`<table>
<thead>
<tr>
<th align="center">abc</th>
<th align="right">defghi</th>
</tr>
</thead>
<tbody>
<tr>
<td align="center">bar</td>
<td align="right">baz</td>
</tr>
</tbody>
</table>
`,
				199,
				"Table",
			},
			{
				"| f\\|oo  |\n" +
					"| ------ |\n" +
					"| b `\\|` az |\n" +
					"| b **\\|** im |",
				`<table>
<thead>
<tr>
<th>f|oo</th>
</tr>
</thead>
<tbody>
<tr>
<td>b <code>|</code> az</td>
</tr>
<tr>
<td>b <strong>|</strong> im</td>
</tr>
</tbody>
</table>
`,
				200,
				"Table",
			},
			{
				`| abc | def |
| --- | --- |
| bar | baz |
> bar`,
				`<table>
<thead>
<tr>
<th>abc</th>
<th>def</th>
</tr>
</thead>
<tbody>
<tr>
<td>bar</td>
<td>baz</td>
</tr>
</tbody>
</table>
<blockquote>
<p>bar</p>
</blockquote>
`,
				201,
				"Table",
			},
			{
				`| abc | def |
| --- | --- |
| bar | baz |
bar

bar`,
				`<table>
<thead>
<tr>
<th>abc</th>
<th>def</th>
</tr>
</thead>
<tbody>
<tr>
<td>bar</td>
<td>baz</td>
</tr>
<tr>
<td>bar</td>
<td></td>
</tr>
</tbody>
</table>
<p>bar</p>
`,
				202,
				"Table",
			},
			{
				`| abc | def |
| --- |
| bar |`,
				`<p>| abc | def |
| --- |
| bar |</p>
`,
				203,
				"Table",
			},
			{
				`| abc | def |
| --- | --- |
| bar |
| bar | baz | boo |`,
				`<table>
<thead>
<tr>
<th>abc</th>
<th>def</th>
</tr>
</thead>
<tbody>
<tr>
<td>bar</td>
<td></td>
</tr>
<tr>
<td>bar</td>
<td>baz</td>
</tr>
</tbody>
</table>
`,
				204,
				"Table",
			},
			{
				`| abc | def |
| --- | --- |`,
				`<table>
<thead>
<tr>
<th>abc</th>
<th>def</th>
</tr>
</thead>
</table>
`,
				205,
				"Table",
			},
		},
		"Task list item": {
			{
				`- [ ] foo
- [x] bar`,
				`<ul>
<li><input disabled="" type="checkbox"> foo</li>
<li><input checked="" disabled="" type="checkbox"> bar</li>
</ul>
`,
				279,
				"Task list item",
			},
			{
				`- [x] foo
  - [ ] bar
  - [x] baz
- [ ] bim`,
				`<ul>
<li><input checked="" disabled="" type="checkbox"> foo
<ul>
<li><input disabled="" type="checkbox"> bar</li>
<li><input checked="" disabled="" type="checkbox"> baz</li>
</ul>
</li>
<li><input disabled="" type="checkbox"> bim</li>
</ul>
`,
				280,
				"Task list item",
			},
		},
		"Strikethrough": {
			{
				`~~Hi~~ Hello, ~there~ world!`,
				`<p><del>Hi</del> Hello, <del>there</del> world!</p>
`,
				491,
				"Strikethrough",
			},
			{
				`This ~~has a

new paragraph~~.`,
				`<p>This ~~has a</p>
<p>new paragraph~~.</p>
`,
				492,
				"Strikethrough",
			},
			{
				`This will ~~~not~~~ strike.`,
				`<p>This will ~~~not~~~ strike.</p>
`,
				493,
				"Strikethrough",
			},
		},
		"AutoLinks": {
			{
				`www.commonmark.org`,
				`<p><a href="https://www.commonmark.org">www.commonmark.org</a></p>
`,
				622,
				"AutoLinks",
			},
			{
				`Visit www.commonmark.org/help for more information.`,
				`<p>Visit <a href="https://www.commonmark.org/help">www.commonmark.org/help</a> for more information.</p>
`,
				623,
				"AutoLinks",
			},
			{
				`Visit www.commonmark.org.

Visit www.commonmark.org/a.b.`,
				`<p>Visit <a href="https://www.commonmark.org">www.commonmark.org</a>.</p>
<p>Visit <a href="https://www.commonmark.org/a.b">www.commonmark.org/a.b</a>.</p>
`,
				624,
				"AutoLinks",
			},
			{
				`www.google.com/search?q=Markup+(business)

www.google.com/search?q=Markup+(business)))

(www.google.com/search?q=Markup+(business))

(www.google.com/search?q=Markup+(business)`,
				`<p><a href="https://www.google.com/search?q=Markup+(business)">www.google.com/search?q=Markup+(business)</a></p>
<p><a href="https://www.google.com/search?q=Markup+(business)">www.google.com/search?q=Markup+(business)</a>))</p>
<p>(<a href="https://www.google.com/search?q=Markup+(business)">www.google.com/search?q=Markup+(business)</a>)</p>
<p>(<a href="https://www.google.com/search?q=Markup+(business)">www.google.com/search?q=Markup+(business)</a></p>
`,
				625,
				"AutoLinks",
			},
			{
				`www.google.com/search?q=(business))+ok`,
				`<p><a href="https://www.google.com/search?q=(business))+ok">www.google.com/search?q=(business))+ok</a></p>
`,
				626,
				"AutoLinks",
			},
			{
				`www.google.com/search?q=commonmark&hl=en

www.google.com/search?q=commonmark&hl;`,
				`<p><a href="https://www.google.com/search?q=commonmark&amp;hl=en">www.google.com/search?q=commonmark&amp;hl=en</a></p>
<p><a href="https://www.google.com/search?q=commonmark">www.google.com/search?q=commonmark</a>&amp;hl;</p>
`,
				627,
				"AutoLinks",
			},
			{
				`www.commonmark.org/he<lp`,
				`<p><a href="https://www.commonmark.org/he">www.commonmark.org/he</a>&lt;lp</p>
`,
				628,
				"AutoLinks",
			},
			{
				`http://commonmark.org

(Visit https://encrypted.google.com/search?q=Markup+(business))`,
				`<p><a href="http://commonmark.org">http://commonmark.org</a></p>
<p>(Visit <a href="https://encrypted.google.com/search?q=Markup+(business)">https://encrypted.google.com/search?q=Markup+(business)</a>)</p>
`,
				629,
				"AutoLinks",
			},
			{
				`foo@bar.baz`,
				`<p><a href="mailto:foo@bar.baz">foo@bar.baz</a></p>
`,
				630,
				"AutoLinks",
			},
			{
				`hello@mail+xyz.example isn't valid, but hello+xyz@mail.example is.`,
				`<p>hello@mail+xyz.example isn't valid, but <a href="mailto:hello+xyz@mail.example">hello+xyz@mail.example</a> is.</p>
`,
				631,
				"AutoLinks",
			},
			{
				`a.b-c_d@a.b

a.b-c_d@a.b.

a.b-c_d@a.b-

a.b-c_d@a.b_`,
				`<p><a href="mailto:a.b-c_d@a.b">a.b-c_d@a.b</a></p>
<p><a href="mailto:a.b-c_d@a.b">a.b-c_d@a.b</a>.</p>
<p>a.b-c_d@a.b-</p>
<p>a.b-c_d@a.b_</p>
`,
				632,
				"AutoLinks",
			},
			{
				`mailto:foo@bar.baz

mailto:a.b-c_d@a.b

mailto:a.b-c_d@a.b.

mailto:a.b-c_d@a.b/

mailto:a.b-c_d@a.b-

mailto:a.b-c_d@a.b_

xmpp:foo@bar.baz

xmpp:foo@bar.baz.`,
				`<p><a href="mailto:foo@bar.baz">mailto:foo@bar.baz</a></p>
<p><a href="mailto:a.b-c_d@a.b">mailto:a.b-c_d@a.b</a></p>
<p><a href="mailto:a.b-c_d@a.b">mailto:a.b-c_d@a.b</a>.</p>
<p><a href="mailto:a.b-c_d@a.b">mailto:a.b-c_d@a.b</a>/</p>
<p>mailto:a.b-c_d@a.b-</p>
<p>mailto:a.b-c_d@a.b_</p>
<p><a href="xmpp:foo@bar.baz">xmpp:foo@bar.baz</a></p>
<p><a href="xmpp:foo@bar.baz">xmpp:foo@bar.baz</a>.</p>
`,
				633,
				"AutoLinks",
			},
			{
				`xmpp:foo@bar.baz/txt

xmpp:foo@bar.baz/txt@bin

xmpp:foo@bar.baz/txt@bin.com`,
				`<p><a href="xmpp:foo@bar.baz/txt">xmpp:foo@bar.baz/txt</a></p>
<p><a href="xmpp:foo@bar.baz/txt@bin">xmpp:foo@bar.baz/txt@bin</a></p>
<p><a href="xmpp:foo@bar.baz/txt@bin.com">xmpp:foo@bar.baz/txt@bin.com</a></p>
`,
				634,
				"AutoLinks",
			},
			{
				`xmpp:foo@bar.baz/txt/bin`,
				`<p><a href="xmpp:foo@bar.baz/txt">xmpp:foo@bar.baz/txt</a>/bin</p>
`,
				635,
				"AutoLinks",
			},
		},
		"Disallowed Raw HTML": {
			{
				`<strong> <title> <style> <em>

<blockquote>
  <xmp> is disallowed.  <XMP> is also disallowed.
</blockquote>`,
				`<p><strong> &lt;title&gt; &lt;style&gt; <em></p>
<blockquote>
  <xmp> is disallowed.  <XMP> is also disallowed.
</blockquote>
`,
				657,
				"Disallowed Raw HTML",
			},
		},
	}
}
