package day12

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

func TestProductExceptSelf(t *testing.T) {
	check(t, ProductExceptSelf([]int{1, 2, 3, 4}), []int{24, 12, 8, 6})
}
