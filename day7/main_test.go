package day7

import (
	"github.com/dementati/aoc2026-go/shared"
	"testing"
)

func TestStar1(t *testing.T) {
	tests := []shared.TestCase{
		shared.FileCase(t, "input.txt", "input.txt", "16477,15111"),
	}

	shared.RunTests(t, Star1, tests)
}

func TestStar2(t *testing.T) {
	tests := []shared.TestCase{}

	shared.RunTests(t, Star2, tests)
}
