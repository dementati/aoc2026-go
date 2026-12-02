package shared

import (
	"strconv"
	"strings"
)

func SplitIntegerLines(str string) ([]int, error) {
	lines := strings.Split(str, "\n")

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
