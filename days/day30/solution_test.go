package day30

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

func TestMergeK(t *testing.T) {
	h := MergeK([]*ListNode{{1, &ListNode{Val: 4}}, {Val: 2}})
	var got []int
	for ; h != nil; h = h.Next {
		got = append(got, h.Val)
	}
	check(t, got, []int{1, 2, 4})
}
