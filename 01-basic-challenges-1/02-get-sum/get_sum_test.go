// hello_world_test.go
package main

import "testing"

func TestHelloWorld(t *testing.T) {
	num1 := 5
	num2 := 7
	want := num1 + num2
	got := getSum(num1,num2)
	if got != want {
		t.Errorf("getSum() = %q, want %q", got, want)
	}
}