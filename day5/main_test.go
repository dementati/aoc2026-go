package day5

import (
	"github.com/dementati/aoc2026-go/shared"
	"testing"
)

func TestExecute(t *testing.T) {
	tests := []shared.TestCase{
		shared.Case("", "[9] [oct] [bksp]", 1),
		shared.Case("", "[9] [oct] [oct]", 13),
		shared.Case("", "[9] [*9] [/2]", 40),
		shared.Case("", "[9] [*9] [1->9]", 89),
	}

	shared.RunTests(t, func(input string) (any, error) {
		ins, err := parse(input)
		if err != nil {
			return nil, err
		}

		return execute(ins)
	}, tests)
}

func TestStar1(t *testing.T) {
	tests := []shared.TestCase{}

	shared.RunTests(t, Star1, tests)
}

func TestStar2(t *testing.T) {
	tests := []shared.TestCase{}

	shared.RunTests(t, Star2, tests)
}
