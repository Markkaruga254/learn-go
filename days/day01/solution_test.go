package day01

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

func TestFizzBuzz(t *testing.T) {
	check(t, FizzBuzz(5), []string{"1", "2", "Fizz", "4", "Buzz"})
	if got := FizzBuzz(15); len(got) != 15 || got[14] != "FizzBuzz" {
		t.Errorf("FizzBuzz(15) = %v", got)
	}
}
