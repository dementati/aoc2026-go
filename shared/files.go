package shared

import (
	"os"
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
