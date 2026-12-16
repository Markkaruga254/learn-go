package day22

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

func TestCoinChange(t *testing.T) {
	check(t, CoinChange([]int{1, 2, 5}, 11), 3)
	check(t, CoinChange([]int{2}, 3), -1)
}
