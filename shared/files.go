package shared

import (
	"os"
	"strconv"
	"strings"
)

func ReadFileAsStr(name string) (string, error) {
	data, err := os.ReadFile(name)

	if err != nil {
		return "", err
	}

	content := string(data)
	return strings.TrimSpace(content), nil
}

func ReadFileAsLines(name string) ([]string, error) {
	content, err := ReadFileAsStr(name)

	if err != nil {
		return nil, err
	}

	return strings.Split(content, "\n"), nil
}

func ReadFileAsIntegerLines(name string) ([]int, error) {
	lines, err := ReadFileAsLines(name)

	if err != nil {
		return nil, err
	}

	out := make([]int, 0, len(lines))
	for _, x := range lines {
		i, err := strconv.Atoi(x)

		if err != nil {
			return nil, err
		}

		out = append(out, i)
	}

	return out, nil
}
