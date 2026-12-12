package main

import "testing"

func TestGreet(t *testing.T) {
	result := Greet("Aizen")
	expected := "Hello, Aizen"
	if result != expected {
		t.Errorf("Greet() = %q, want %q", result, expected)
	}
}
