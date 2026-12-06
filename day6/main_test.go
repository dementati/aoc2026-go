package day6

import (
	"github.com/dementati/aoc2026-go/shared"
	"testing"
)

func TestStar1(t *testing.T) {
	tests := []shared.TestCase{
		shared.FileCase(t, "input.txt", "input.txt", "1360"),
	}

	shared.RunTests(t, Star1, tests)
}

func TestStar2(t *testing.T) {
	tests := []shared.TestCase{
		shared.FileCase(t, "input.txt", "input.txt", "46,37"),
	}

	shared.RunTests(t, Star2, tests)
}
