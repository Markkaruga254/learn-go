package day20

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

func TestClimb(t *testing.T) {
	check(t, Climb(2), 2)
	check(t, Climb(5), 8)
}
