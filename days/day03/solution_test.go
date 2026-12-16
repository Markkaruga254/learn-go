package day03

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

func TestMaxProfit(t *testing.T) {
	check(t, MaxProfit([]int{7, 1, 5, 3, 6, 4}), 5)
	check(t, MaxProfit([]int{7, 6, 4}), 0)
}
