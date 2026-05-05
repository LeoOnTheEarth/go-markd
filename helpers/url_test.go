package helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_EscapeUrlString(t *testing.T) {
	assert.Equal(t, "https://example.com?foo=bar&bar=foo", EscapeUrlString(`https://example.com?foo=bar&bar=foo`))
	assert.Equal(t, "example.com?foo=bar%20%2580%7C100", EscapeUrlString(`example.com?foo=bar %2580|100`))
	assert.Equal(t, "example.com?foo=bar%20%7B80%7c100", EscapeUrlString(`example.com?foo=bar%20%7B80%7c100`))
	assert.Equal(t, "https://%E6%B8%AC%E8%A9%A6?foo=%5B123%5D&bar=foo", EscapeUrlString(`https://測試?foo=[123]&bar=foo`))
}
