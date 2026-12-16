package day14

import (
	"reflect"
	"sort"
	"testing"
)

func check(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestTopK(t *testing.T) {
	got := TopK([]int{1, 1, 1, 2, 2, 3}, 2)
	sort.Ints(got)
	check(t, got, []int{1, 2})
}
