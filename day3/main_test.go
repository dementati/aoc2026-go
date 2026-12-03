package day3

import (
	"github.com/dementati/aoc2026-go/shared"
	"testing"
)

func TestStar1(t *testing.T) {
	tests := []shared.TestCase{
		shared.FileCase(t, "example", "example.txt", 2),
		shared.FileCase(t, "exampleFull", "example2.txt", 30),
		shared.FileCase(t, "input", "input.txt", 312),
	}

	shared.RunTests(t, Star1, tests)
}

func TestStar2(t *testing.T) {
	tests := []shared.TestCase{
		shared.FileCase(t, "example3", "example3.txt", 5),
		shared.FileCase(t, "example4", "example4.txt", 196),
		shared.FileCase(t, "input", "input.txt", 1417),
	}

	shared.RunTests(t, Star2, tests)
}
