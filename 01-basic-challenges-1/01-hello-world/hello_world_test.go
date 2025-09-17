// hello_world_test.go
package main

import "testing"

func TestHelloWorld(t *testing.T) {
	want := "Hello, World!"
	got := helloWorld()
	if got != want {
		t.Errorf("helloWorld() = %q, want %q", got, want)
	}
}