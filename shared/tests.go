package shared

import (
	"testing"
)

type Solver func(input string) (any, error)

type TestCase struct {
	Name  string
	Input string
	Want  any
}

func Case(name string, input string, want any) TestCase {
	return TestCase{Name: name, Input: input, Want: want}
}

func FileCase(t *testing.T, name string, path string, want any) TestCase {
	content, err := ReadFileAsStr(path)

	if err != nil {
		t.Fatalf("couldn't read file from path %v", path)
	}

	return Case(name, content, want)
}

func RunTests(t *testing.T, solver Solver, cases []TestCase) {
	for _, tt := range cases {
		name := tt.Name
		if name == "" {
			name = tt.Input
		}

		t.Run(name, func(t *testing.T) {
			got, err := solver(tt.Input)

			if err != nil {
				t.Fatalf("wanted %v but got error %v", tt.Want, err)
			}

			if got != tt.Want {
				t.Fatalf("got %v but wanted %v", got, tt.Want)
			}
		})
	}
}
