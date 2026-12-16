package day02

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

func TestReverse(t *testing.T) {
	check(t, Reverse("golang"), "gnalog")
	check(t, Reverse("héllo"), "olléh")
}
