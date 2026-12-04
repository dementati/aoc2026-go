package day4

import "strings"

func match(window int, line string) bool {
	for i := 0; i < len(line); i += window {
		for j := i + window; j < len(line); j += window {
			for k := range window {
				if j+k >= len(line) {
					break
				}

				if line[i+k] != line[j+k] && line[i+k] != '?' && line[j+k] != '?' {
					return false
				}
			}
		}
	}

	return true
}

func count(line string) int {
	window := 1
	for window <= len(line) {
		if match(window, line) {
			return window
		}

		window++
	}

	return window
}

func Star1(input string) (any, error) {
	lines := strings.Split(input, "\n")

	out := 0
	for _, line := range lines {
		out += count(line)
	}

	return out, nil
}

func Star2(input string) (any, error) {
	input = strings.ReplaceAll(input, "\n", "")
	return count(input), nil
}
