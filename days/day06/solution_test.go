package day06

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

func TestIsValid(t *testing.T) {
	check(t, IsValid("()[]{}"), true)
	check(t, IsValid("(]"), false)
	check(t, IsValid("("), false)
}
