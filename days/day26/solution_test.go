package day26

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

func TestSearchRotated(t *testing.T) {
	check(t, SearchRotated([]int{4, 5, 6, 7, 0, 1, 2}, 0), 4)
	check(t, SearchRotated([]int{1}, 0), -1)
}
