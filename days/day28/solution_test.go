package day28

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

func TestLIS(t *testing.T) {
	check(t, LIS([]int{10, 9, 2, 5, 3, 7, 101, 18}), 4)
}
