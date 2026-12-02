package day2

import (
	"github.com/dementati/aoc2026-go/shared"
	"testing"
)

func TestStar1(t *testing.T) {
	tests := []shared.TestCase{
		shared.Case("example1", "obbvb", 16),
		shared.Case("example2", "rvvvbg", 33),
		shared.FileCase(t, "input", "input.txt", 3604),
	}

	shared.RunTests(t, Star1, tests)
}

func TestStar2(t *testing.T) {
	tests := []shared.TestCase{
		shared.Case("example1", "rybryb", 32),
		shared.Case("example2", "vrvbvg", 33),
		shared.FileCase(t, "input", "input.txt", 5965),
	}

	shared.RunTests(t, Star2, tests)
}
