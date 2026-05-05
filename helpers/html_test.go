package helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_EscapeHtmlString(t *testing.T) {
	assert.Equal(t, "&quot;foo&quot;", EscapeHtmlString(`"foo"`))
	assert.Equal(t, "'foo'", EscapeHtmlString("'foo'"))
	assert.Equal(t, "&lt;foo&gt;", EscapeHtmlString("<foo>"))
	assert.Equal(t, "foo &amp; bar", EscapeHtmlString("foo & bar"))
	assert.Equal(t, "&lt;&quot;foo&quot;='&amp;bar'&gt;", EscapeHtmlString(`<"foo"='&bar'>`))
	assert.Equal(t, "foo bar", EscapeHtmlString("foo bar"))
}

func Test_UnescapeHtmlEntity(t *testing.T) {
	assert.Equal(t, "&", UnescapeHtmlEntity("&"))
	assert.Equal(t, "&abc:", UnescapeHtmlEntity("&abc:"))
	assert.Equal(t, "&;", UnescapeHtmlEntity("&;"))
	assert.Equal(t, "&#;", UnescapeHtmlEntity("&#;"))
	assert.Equal(t, "&#x;", UnescapeHtmlEntity("&#x;"))
	assert.Equal(t, replacementCharacter, UnescapeHtmlEntity("&#0;"))
	assert.Equal(t, "&#12345678;", UnescapeHtmlEntity("&#12345678;"))
	assert.Equal(t, "&", UnescapeHtmlEntity("&amp;"))
	assert.Equal(t, `"`, UnescapeHtmlEntity("&quot;"))
	assert.Equal(t, "\u00a0", UnescapeHtmlEntity("&nbsp;"))
	assert.Equal(t, "*", UnescapeHtmlEntity("&#42;"))
	assert.Equal(t, "Ӓ", UnescapeHtmlEntity("&#1234;"))
	assert.Equal(t, "ആ", UnescapeHtmlEntity("&#XD06;"))
}
