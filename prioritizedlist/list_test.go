package prioritizedlist

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type testValue struct {
	number int
}

func Test_Add1(t *testing.T) {
	list := &PrioritizedList[int]{}

	list.Add(10, 10)
	assert.Equal(t, 10, list.first.value)
	assert.Equal(t, 10, list.last.value)

	list.Add(20, 20)
	assert.Equal(t, 20, list.first.value)
	assert.Equal(t, 10, list.first.next.value)
	assert.Equal(t, 10, list.last.value)

	list.Add(15, 15)
	assert.Equal(t, 20, list.first.value)
	assert.Equal(t, 15, list.first.next.value)
	assert.Equal(t, 10, list.first.next.next.value)
	assert.Equal(t, 10, list.last.value)

	list.Add(5, 5)
	assert.Equal(t, 20, list.first.value)
	assert.Equal(t, 15, list.first.next.value)
	assert.Equal(t, 10, list.first.next.next.value)
	assert.Equal(t, 5, list.first.next.next.next.value)
	assert.Equal(t, 5, list.last.value)

	list.Add(11, 10)
	assert.Equal(t, 20, list.first.value)
	assert.Equal(t, 15, list.first.next.value)
	assert.Equal(t, 10, list.first.next.next.value)
	assert.Equal(t, 11, list.first.next.next.next.value)
	assert.Equal(t, 5, list.first.next.next.next.next.value)
	assert.Equal(t, 5, list.last.value)
}

func Test_Add2(t *testing.T) {
	list := &PrioritizedList[*testValue]{}
	v1 := &testValue{10}
	v2 := &testValue{20}
	v3 := &testValue{15}
	v4 := &testValue{5}
	v5 := &testValue{11}

	list.Add(v1, 10)
	assert.Equal(t, v1, list.first.value)
	assert.Equal(t, v1, list.last.value)

	list.Add(v2, 20)
	assert.Equal(t, v2, list.first.value)
	assert.Equal(t, v1, list.first.next.value)
	assert.Equal(t, v1, list.last.value)

	list.Add(v3, 15)
	assert.Equal(t, v2, list.first.value)
	assert.Equal(t, v3, list.first.next.value)
	assert.Equal(t, v1, list.first.next.next.value)
	assert.Equal(t, v1, list.last.value)

	list.Add(v4, 5)
	assert.Equal(t, v2, list.first.value)
	assert.Equal(t, v3, list.first.next.value)
	assert.Equal(t, v1, list.first.next.next.value)
	assert.Equal(t, v4, list.first.next.next.next.value)
	assert.Equal(t, v4, list.last.value)

	list.Add(v5, 10)
	assert.Equal(t, v2, list.first.value)
	assert.Equal(t, v3, list.first.next.value)
	assert.Equal(t, v1, list.first.next.next.value)
	assert.Equal(t, v5, list.first.next.next.next.value)
	assert.Equal(t, v4, list.first.next.next.next.next.value)
	assert.Equal(t, v4, list.last.value)
}

func Test_Values1(t *testing.T) {
	list := &PrioritizedList[int]{}

	list.Add(10, 10)
	list.Add(20, 20)
	list.Add(15, 15)
	list.Add(5, 5)
	list.Add(11, 10)

	expected := []int{20, 15, 10, 11, 5}

	for i, v := range list.Values() {
		assert.Equal(t, expected[i], v)
	}

	for i, v := range list.Values() {
		if v == 11 {
			assert.Equal(t, 3, i)
			break
		}
	}
}

func Test_Values2(t *testing.T) {
	list := &PrioritizedList[*testValue]{}
	v1 := &testValue{10}
	v2 := &testValue{20}
	v3 := &testValue{15}
	v4 := &testValue{5}
	v5 := &testValue{11}

	list.Add(v1, 10)
	list.Add(v2, 20)
	list.Add(v3, 15)
	list.Add(v4, 5)
	list.Add(v5, 10)

	expected := []int{20, 15, 10, 11, 5}

	for i, v := range list.Values() {
		assert.Equal(t, expected[i], v.number)
	}

	for i, v := range list.Values() {
		if v.number == 11 {
			assert.Equal(t, 3, i)
			break
		}
	}
}

func Test_Replace1(t *testing.T) {
	list := &PrioritizedList[int]{}
	expected := []int{20, 16, 10, 11, 5}

	list.Add(10, 10)
	list.Add(20, 20)
	list.Add(15, 15)
	list.Add(5, 5)
	list.Add(11, 10)

	list.Replace(15, 16, 16)
	for i, v := range list.Values() {
		assert.Equal(t, expected[i], v)
	}

	list.Replace(10, 12, 10)
	expected = []int{20, 16, 11, 12, 5}
	for i, v := range list.Values() {
		assert.Equal(t, expected[i], v)
	}
}

func Test_Replace2(t *testing.T) {
	list := &PrioritizedList[*testValue]{}
	v1 := &testValue{10}
	v2 := &testValue{20}
	v3 := &testValue{15}
	v4 := &testValue{5}
	v5 := &testValue{11}
	v6 := &testValue{16}
	v7 := &testValue{12}
	expected := []int{20, 16, 10, 11, 5}

	list.Add(v1, 10)
	list.Add(v2, 20)
	list.Add(v3, 15)
	list.Add(v4, 5)
	list.Add(v5, 10)

	list.Replace(v3, v6, 16)
	for i, v := range list.Values() {
		assert.Equal(t, expected[i], v.number)
	}

	list.Replace(v1, v7, 10)
	expected = []int{20, 16, 11, 12, 5}
	for i, v := range list.Values() {
		assert.Equal(t, expected[i], v.number)
	}
}

func Test_Remove1(t *testing.T) {
	list := &PrioritizedList[int]{}
	expected := []int{20, 10, 11, 5}

	list.Add(10, 10)
	list.Add(20, 20)
	list.Add(15, 15)
	list.Add(5, 5)
	list.Add(11, 10)

	list.Remove(15)

	for i, v := range list.Values() {
		assert.Equal(t, expected[i], v)
	}

	list.Remove(100)

	for i, v := range list.Values() {
		assert.Equal(t, expected[i], v)
	}

	list.Remove(20)
	expected = []int{10, 11, 5}
	for i, v := range list.Values() {
		assert.Equal(t, expected[i], v)
	}

	list.Remove(5)
	expected = []int{10, 11}
	for i, v := range list.Values() {
		assert.Equal(t, expected[i], v)
	}
}

func Test_Remove2(t *testing.T) {
	list := &PrioritizedList[*testValue]{}
	v1 := &testValue{10}
	v2 := &testValue{20}
	v3 := &testValue{15}
	v4 := &testValue{5}
	v5 := &testValue{11}
	v6 := &testValue{100}
	expected := []int{20, 10, 11, 5}

	list.Add(v1, 10)
	list.Add(v2, 20)
	list.Add(v3, 15)
	list.Add(v4, 5)
	list.Add(v5, 10)

	list.Remove(v3)

	for i, v := range list.Values() {
		assert.Equal(t, expected[i], v.number)
	}

	list.Remove(v6)

	for i, v := range list.Values() {
		assert.Equal(t, expected[i], v.number)
	}

	list.Remove(v2)
	expected = []int{10, 11, 5}
	for i, v := range list.Values() {
		assert.Equal(t, expected[i], v.number)
	}

	list.Remove(v4)
	expected = []int{10, 11}
	for i, v := range list.Values() {
		assert.Equal(t, expected[i], v.number)
	}
}
