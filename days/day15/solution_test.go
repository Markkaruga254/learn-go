package day15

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

func TestReverseList(t *testing.T) {
	h := ReverseList(&ListNode{1, &ListNode{2, nil}})
	if h == nil || h.Next == nil {
		t.Fatal("list too short")
	}
	check(t, []int{h.Val, h.Next.Val}, []int{2, 1})
}
