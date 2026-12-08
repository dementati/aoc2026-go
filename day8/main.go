package day8

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func n(i, seedn int) int {
	l := seedn
	n := 0
	for l-1 < i {
		n += 1
		l += n
	}

	return n
}

func o(i, n, seedn int) int {
	return n*(n+1)/2 + n + seedn - i - 2
}

func pw(i int, seed string) byte {
	if i < len(seed) {
		return seed[i]
	} else {
		return pw(o(i, n(i, len(seed)), len(seed)), seed)
	}
}

func password(seed string, start int, length int) string {
	var out strings.Builder

	for i := start - 1; i < start-1+length; i++ {
		out.WriteByte(pw(i, seed))
	}

	return out.String()
}

var inputRe = regexp.MustCompile(`^Seed: (\w+)\nPassword start: (\d+)\nPassword length: (\d+)$`)

func parse(input string) (seed string, start, length int, err error) {
	m := inputRe.FindStringSubmatch(input)
	if m == nil {
		return "", 0, 0, fmt.Errorf("input doesn't match %v", inputRe)
	}

	start, _ = strconv.Atoi(m[2])
	length, _ = strconv.Atoi(m[3])
	return m[1], start, length, nil
}

func Star1(input string) (any, error) {
	seed, start, length, err := parse(input)
	if err != nil {
		return nil, err
	}

	return password(seed, start, length), nil
}

func Star2(input string) (any, error) {
	seed, start, length, err := parse(input)
	if err != nil {
		return nil, err
	}

	return password(seed, start+100000000000000, length), nil
}
