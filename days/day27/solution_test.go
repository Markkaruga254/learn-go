package day27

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

func TestKthLargest(t *testing.T) {
	check(t, KthLargest([]int{3, 2, 1, 5, 6, 4}, 2), 5)
}
