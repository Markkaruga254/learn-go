package day24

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

func TestSubsets(t *testing.T) {
	got := Subsets([]int{1, 2, 3})
	seen := map[int]bool{}
	for _, s := range got {
		mask := 0
		for _, v := range s {
			mask |= 1 << v
		}
		seen[mask] = true
	}
	check(t, len(got), 8)
	check(t, len(seen), 8)
}
