package day19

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

func TestNumIslands(t *testing.T) {
	check(t, NumIslands([][]byte{[]byte("110"), []byte("010"), []byte("001")}), 2)
}
