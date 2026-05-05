package common

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_ReadLines_SmallContents(t *testing.T) {
	var index int
	var line string
	lines := []string{
		"一、FOOBAR",
		"二、FOO",
		"三、BAR",
		"四、1234567890",
		"",
		"五、foobar",
		"六、foo",
		"七、bar",
	}
	r := strings.NewReader(strings.Join(lines, "\n"))

	for index, line = range ReadLines(r) {
		assert.Equal(t, lines[index], line)
	}

	r = strings.NewReader(strings.Join(lines, "\n"))
	for index, line = range ReadLines(r) {
		if index == 3 {
			break
		}
	}
	assert.Equal(t, 3, index)
	assert.Equal(t, "四、1234567890", line)
}

func Test_ReadLines_LargeContents(t *testing.T) {
	var index int
	var line string
	var lines []string
	baseLines := []string{
		"一、FOOBAR",
		"二、FOO",
		"三、BAR",
		"四、1234567890",
		"",
		"五、foobar",
		"六、foo",
		"七、bar",
	}

	for i := 0; i < 1000; i++ {
		lines = append(lines, baseLines...)
	}

	r := strings.NewReader(strings.Join(lines, "\n"))

	for index, line = range ReadLines(r) {
		assert.Equal(t, lines[index], line)
	}

	r = strings.NewReader(strings.Join(lines, "\n"))
	for index, line = range ReadLines(r) {
		if index == 11 {
			break
		}
	}
	assert.Equal(t, 11, index)
	assert.Equal(t, "四、1234567890", line)
}

func Test_ReadLines_WithWindowsNewline(t *testing.T) {
	var index int
	var line string
	lines := []string{
		"一、FOOBAR",
		"二、FOO",
		"三、BAR",
		"四、1234567890",
		"",
		"五、foobar",
		"六、foo",
		"七、bar",
	}
	r := strings.NewReader(strings.Join(lines, "\r\n"))

	for index, line = range ReadLines(r) {
		assert.Equal(t, lines[index], line)
	}

	r = strings.NewReader(strings.Join(lines, "\r\n"))
	for index, line = range ReadLines(r) {
		if index == 3 {
			break
		}
	}
	assert.Equal(t, 3, index)
	assert.Equal(t, "四、1234567890", line)
}

func Test_ReadLines_EmptyLastLine_1(t *testing.T) {
	var index int
	var line string
	lines := []string{
		"一、FOOBAR",
		"二、FOO",
		"三、BAR",
		"四、1234567890",
		"",
		"五、foobar",
		"六、foo",
		"七、bar",
		"",
	}
	r := strings.NewReader(strings.Join(lines, "\n"))

	for index, line = range ReadLines(r) {
		assert.Equal(t, lines[index], line)
	}

	assert.Equal(t, 7, index)
}

func Test_ReadLines_EmptyLastLine_2(t *testing.T) {
	var index int
	var line string
	lines := []string{
		"一、FOOBAR",
		"二、FOO",
		"三、BAR",
		"四、1234567890",
		"",
		"五、foobar",
		"六、foo",
		"七、bar",
		"",
		"",
	}
	r := strings.NewReader(strings.Join(lines, "\n"))

	for index, line = range ReadLines(r) {
		assert.Equal(t, lines[index], line)
	}

	assert.Equal(t, 8, index)
}
