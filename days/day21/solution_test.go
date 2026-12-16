package day21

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

func TestRob(t *testing.T) {
	check(t, Rob([]int{2, 7, 9, 3, 1}), 12)
}
