package day5

import (
	"maps"
	"strconv"
	"strings"
)

type instruction struct {
	op string
	p1 int
	p2 int
}

type intSet map[int]struct{}

func parse(input string) ([]instruction, error) {
	ins := make([]instruction, 0)
	for _, in := range strings.Split(input, " ") {
		in = in[1 : len(in)-1]

		if in == "bksp" || in == "oct" {
			ins = append(ins, instruction{op: in, p1: 0, p2: 0})
		} else if in[0] == '*' {
			p1, err := strconv.Atoi(in[1:])
			if err != nil {
				return nil, err
			}
			ins = append(ins, instruction{op: "mul", p1: p1, p2: 0})
		} else if in[0] == '/' {
			p1, err := strconv.Atoi(in[1:])
			if err != nil {
				return nil, err
			}
			ins = append(ins, instruction{op: "div", p1: p1, p2: 0})
		} else {
			parts := strings.Split(in, "->")

			p1, err := strconv.Atoi(parts[0])
			if err != nil {
				return nil, err
			}

			if len(parts) == 1 {
				ins = append(ins, instruction{op: "val", p1: p1, p2: 0})
				continue
			}

			p2, err := strconv.Atoi(parts[1])
			if err != nil {
				return nil, err
			}
			ins = append(ins, instruction{op: "rep", p1: p1, p2: p2})
		}
	}

	return ins, nil
}

func executeInstruction(val int, in instruction) (int, error) {
	var err error
	switch in.op {
	case "val":
		val = val*10 + in.p1
	case "mul":
		val *= in.p1
	case "div":
		val /= in.p1
	case "rep":
		s := strconv.Itoa(val)
		p1s := strconv.Itoa(in.p1)
		p2s := strconv.Itoa(in.p2)
		s = strings.ReplaceAll(s, p1s, p2s)
		val, err = strconv.Atoi(s)
	case "oct":
		s := strconv.FormatInt(int64(val), 8)
		val, err = strconv.Atoi(s)
	case "bksp":
		val /= 10
	}

	if err != nil {
		return 0, err
	}

	return val, nil
}

func execute(ins []instruction) (int, error) {
	out := 0
	var err error
	for _, in := range ins {
		out, err = executeInstruction(out, in)
		if err != nil {
			return 0, err
		}
	}

	return out, nil
}

func getNumbers(ins []instruction, pressed []instruction) (intSet, error) {
	if len(pressed) == 3 {
		val, err := execute(pressed)
		if err != nil {
			return nil, err
		}

		return intSet{
			val: struct{}{},
		}, nil
	}

	out := intSet{}
	for _, in := range ins {
		res, err := getNumbers(ins, append(pressed, in))
		if err != nil {
			return nil, err
		}
		maps.Copy(out, res)
	}

	return out, nil
}

func Star1(input string) (any, error) {
	ins, err := parse(input)
	if err != nil {
		return nil, err
	}

	numbers, err := getNumbers(ins, []instruction{})
	if err != nil {
		return nil, err
	}

	out := 0
	for x := range numbers {
		out += x
	}

	return out, nil
}

func Star2(input string) (any, error) {
	ins, err := parse(input)
	if err != nil {
		return nil, err
	}

	queue := []int{0}
	visited := intSet{}

	var val int
	for len(queue) > 0 {
		val, queue = queue[0], queue[1:]
		visited[val] = struct{}{}
		for _, in := range ins {
			res, err := executeInstruction(val, in)
			if err != nil {
				return nil, err
			}

			if res > 9999 {
				continue
			}

			_, ok := visited[res]
			if ok {
				continue
			}

			queue = append(queue, res)
		}
	}

	out := 0
	for x := range visited {
		out += x
	}

	return out, nil
}
