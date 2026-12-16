package day18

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

func TestLevelOrder(t *testing.T) {
	check(t, LevelOrder(&TreeNode{1, &TreeNode{Val: 2}, &TreeNode{Val: 3}}), [][]int{{1}, {2, 3}})
}
