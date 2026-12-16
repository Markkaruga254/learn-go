package day16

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

func TestHasCycle(t *testing.T) {
	a := &ListNode{Val: 1}
	check(t, HasCycle(a), false)
	a.Next = a
	check(t, HasCycle(a), true)
}
