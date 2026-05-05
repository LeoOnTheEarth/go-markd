package common

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_NewLinkReferenceDefinitionMap(t *testing.T) {
	m := NewLinkReferenceDefinitionMap()

	assert.Equal(t, 0, len(m.links))
}

func Test_LinkReferenceDefinitionMap_Get(t *testing.T) {
	m := NewLinkReferenceDefinitionMap()
	link1 := NewLink("label1", "/url1", "title1")
	link2 := NewLink("label2", "/url2", "title2")
	m.Add(link1)
	m.Add(link2)

	assert.Equal(t, link1, m.Get("label1"))
	assert.Equal(t, link2, m.Get("label2"))
	assert.Nil(t, m.Get("label3"))
}

func Test_LinkReferenceDefinitionMap_Add(t *testing.T) {
	m := NewLinkReferenceDefinitionMap()
	link1 := NewLink("label1", "/url1", "title1")
	link2 := NewLink("label2", "/url2", "title2")
	link3 := NewLink("label1", "/url3", "title3")

	assert.True(t, m.Add(link1))
	assert.True(t, m.Add(link2))
	assert.False(t, m.Add(link3))

	assert.Equal(t, link1, m.Get("label1"))
	assert.Equal(t, link2, m.Get("label2"))
	assert.Nil(t, m.Get("label3"))
}

func Test_LinkReferenceDefinitionMap_normalizeLinkLabel(t *testing.T) {
	m := NewLinkReferenceDefinitionMap()

	assert.Equal(t, "foo bar xyz", m.normalizeLabel(" FoO BaR Xyz "))
	assert.Equal(t, "foo bar xyz", m.normalizeLabel(" \t\n FoO \t\n BaR \n Xyz \t\n "))

	assert.Equal(t, "fließen", m.normalizeLabel("Fließen"))
	assert.Equal(t, "fließen", m.normalizeLabel("FLIEẞEN"))
}
