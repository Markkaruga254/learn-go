package day09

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

func TestIsPalindrome(t *testing.T) {
	check(t, IsPalindrome("A man, a plan, a canal: Panama"), true)
	check(t, IsPalindrome("race a car"), false)
}
