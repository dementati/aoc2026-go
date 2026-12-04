package day4

import (
	"github.com/dementati/aoc2026-go/shared"
	"testing"
)

func TestStar1(t *testing.T) {
	tests := []shared.TestCase{
		shared.Case("rgbrgbrgbr", "rgbrgbrgbr", 3),
		shared.Case("?rv", "?rv", 2),
	}

	shared.RunTests(t, Star1, tests)
}

func TestStar2(t *testing.T) {
	tests := []shared.TestCase{}

	shared.RunTests(t, Star2, tests)
}
