package day07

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

func TestSearch(t *testing.T) {
	check(t, Search([]int{-1, 0, 3, 5, 9, 12}, 9), 4)
	check(t, Search([]int{1, 3}, 2), -1)
}
