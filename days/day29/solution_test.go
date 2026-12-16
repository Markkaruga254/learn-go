package day29

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

func check(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestGroup(t *testing.T) {
	got := Group([]string{"eat", "tea", "tan", "ate", "nat", "bat"})
	var out []string
	for _, g := range got {
		sort.Strings(g)
		out = append(out, strings.Join(g, " "))
	}
	sort.Strings(out)
	check(t, out, []string{"ate eat tea", "bat", "nat tan"})
}
