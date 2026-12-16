package day08

import (
	"reflect"
	"testing"
)

func check(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestContainsDuplicate(t *testing.T) {
	check(t, ContainsDuplicate([]int{1, 2, 3, 1}), true)
	check(t, ContainsDuplicate([]int{1, 2}), false)
}
