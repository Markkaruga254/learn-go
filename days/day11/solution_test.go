package day11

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

func TestMaxSubArray(t *testing.T) {
	check(t, MaxSubArray([]int{-2, 1, -3, 4, -1, 2, 1, -5, 4}), 6)
	check(t, MaxSubArray([]int{-3, -1}), -1)
}
