package day04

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

func TestTwoSum(t *testing.T) {
	check(t, TwoSum([]int{2, 7, 11, 15}, 9), []int{0, 1})
	check(t, TwoSum([]int{3, 2, 4}, 6), []int{1, 2})
}
