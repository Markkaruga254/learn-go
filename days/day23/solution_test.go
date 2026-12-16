package day23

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

func TestCanFinish(t *testing.T) {
	check(t, CanFinish(2, [][]int{{1, 0}}), true)
	check(t, CanFinish(2, [][]int{{1, 0}, {0, 1}}), false)
}
