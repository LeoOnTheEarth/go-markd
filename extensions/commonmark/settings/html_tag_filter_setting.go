package settings

import "strings"

const NameHtmlTagFilterSetting = "HtmlTagFilterSetting"

type HtmlTagFilterSetting struct {
	filters map[string]bool
}

func NewHtmlTagFilterSetting() *HtmlTagFilterSetting {
	return &HtmlTagFilterSetting{
		filters: map[string]bool{},
	}
}

func (s *HtmlTagFilterSetting) Name() string {
	return NameHtmlTagFilterSetting
}

func (s *HtmlTagFilterSetting) Validate() error {
	return nil
}

func (s *HtmlTagFilterSetting) IsFiltered(tagName string) bool {
	filtered, ok := s.filters[s.normalizeTagName(tagName)]

	return filtered && ok
}

func (s *HtmlTagFilterSetting) Add(tagName string) {
	s.filters[s.normalizeTagName(tagName)] = true
}

func (s *HtmlTagFilterSetting) Remove(tagName string) {
	delete(s.filters, s.normalizeTagName(tagName))
}

func (s *HtmlTagFilterSetting) normalizeTagName(tagName string) string {
	return strings.ToLower(tagName)
}
