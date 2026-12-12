package main

import "testing"

func TestGreet(t *test.T) {
	result := Greet("Aizen")
	expected := "Hello, Aizen"
	if result != expected {
		t.Terrf("Greet() = %q, want %q", result, expected)
	}
}
