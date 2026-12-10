package day9

import (
	"github.com/dementati/aoc2026-go/shared"
	"testing"
)

func TestStar1(t *testing.T) {
	tests := []shared.TestCase{
		shared.FileCase(t, "input.txt", "input.txt", 8126432078),
	}

	shared.RunTests(t, Star1, tests)
}

func TestStar2(t *testing.T) {
	tests := []shared.TestCase{
		shared.FileCase(t, "example.txt", "example.txt", 662985),
		shared.FileCase(t, "large.txt", "large.txt", 2663193),
		shared.FileCase(t, "input.txt", "input.txt", 8780638291),
	}

	shared.RunTests(t, Star2, tests)
}
