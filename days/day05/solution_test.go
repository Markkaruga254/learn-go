package day05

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

func TestIsAnagram(t *testing.T) {
	check(t, IsAnagram("anagram", "nagaram"), true)
	check(t, IsAnagram("rat", "car"), false)
}
