package common

import (
	"strings"
)

type LinkReferenceDefinitionMap struct {
	links map[string]*Link
}

func NewLinkReferenceDefinitionMap() *LinkReferenceDefinitionMap {
	return &LinkReferenceDefinitionMap{
		links: map[string]*Link{},
	}
}

func (m *LinkReferenceDefinitionMap) Get(label string) *Link {
	normalizedLabel := m.normalizeLabel(label)

	if link, exist := m.links[normalizedLabel]; exist {
		return link
	}

	return nil
}

func (m *LinkReferenceDefinitionMap) Add(link *Link) (isNew bool) {
	normalizedLabel := m.normalizeLabel(link.Text)

	if _, exist := m.links[normalizedLabel]; !exist {
		m.links[normalizedLabel] = link
		return true
	}

	return false
}

func (m *LinkReferenceDefinitionMap) normalizeLabel(label string) string {
	sb := strings.Builder{}
	continueSpaceCount := 0

	for _, c := range strings.TrimSpace(label) {
		if c == '\t' || c == '\n' {
			c = ' '
		}
		if c == ' ' {
			continueSpaceCount++
		} else {
			if continueSpaceCount > 0 {
				sb.WriteRune(' ')
				continueSpaceCount = 0
			}
			sb.WriteRune(c)
		}
	}

	return strings.ToLower(sb.String())
}
