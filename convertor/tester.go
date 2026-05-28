package convertor

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

type ConverterTester struct {
}

type ConverterTestSpec struct {
	Markdown string // Markdown content
	HTML     string // Rendered HTML
	Example  int    // Example number
	Section  string // Section name
}

func (tester *ConverterTester) Run(
	assertEqual func(expected, actual, message string) bool,
	specs map[string][]ConverterTestSpec,
	converter *Convertor,
) string {
	sections := slices.Sorted(maps.Keys(specs))
	testCounts := map[string]int{}
	failCounts := map[string]int{}
	output := strings.Builder{}

	for _, section := range sections {
		testCounts[section] = len(specs[section])
		failCounts[section] = 0

		for _, spec := range specs[section] {
			output.WriteString(fmt.Sprintf("[%s] Example: %d => %q\n", section, spec.Example, spec.Markdown))

			node := converter.ConvertString(spec.Markdown)
			result := assertEqual(
				spec.HTML,
				node.String(),
				fmt.Sprintf("[%s] Example: %d => %q", section, spec.Example, spec.Markdown),
			)

			if !result {
				failCounts[section]++
			}
		}
	}

	output.WriteString(fmt.Sprint("\n=== Fail Counts\n"))
	for _, section := range sections {
		output.WriteString(fmt.Sprintf("Section: %s %d/%d\n", section, failCounts[section], testCounts[section]))
	}
	output.WriteString("\n")

	return output.String()
}
