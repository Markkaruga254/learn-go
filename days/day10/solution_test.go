package day10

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

func TestLongest(t *testing.T) {
	check(t, Longest("abcabcbb"), 3)
	check(t, Longest("abba"), 2)
	check(t, Longest(""), 0)
}
