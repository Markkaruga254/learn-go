package day17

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

func TestMaxDepth(t *testing.T) {
	check(t, MaxDepth(&TreeNode{1, nil, &TreeNode{Val: 2}}), 2)
	check(t, MaxDepth(nil), 0)
}
