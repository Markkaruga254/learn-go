package day13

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

func TestMerge(t *testing.T) {
	check(t, Merge([][]int{{8, 10}, {1, 3}, {2, 6}}), [][]int{{1, 6}, {8, 10}})
}
