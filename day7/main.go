package day7

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/dementati/aoc2026-go/shared"
)

type instruction struct {
	op  string
	id  string
	pos shared.Vec
	p1  string
	p2  string
}

var atRe = regexp.MustCompile(`(\w+) is at (\d+),(\d+)`)
var relRe = regexp.MustCompile(`(\w+) is ([+-]\d+),([+-]\d+) from (\w+)`)
var betRe = regexp.MustCompile(`(\w+) is between (\w+) and (\w+)`)

func parse(input string) []instruction {
	out := []instruction{}
	for line := range strings.SplitSeq(input, "\n") {
		if m := atRe.FindStringSubmatch(line); m != nil {
			x, _ := strconv.Atoi(m[2])
			y, _ := strconv.Atoi(m[3])
			out = append(out, instruction{op: "at", id: m[1], pos: shared.Vec{X: x, Y: y}, p1: "", p2: ""})
		} else if m := relRe.FindStringSubmatch(line); m != nil {
			x, _ := strconv.Atoi(m[2])
			y, _ := strconv.Atoi(m[3])
			out = append(out, instruction{op: "rel", id: m[1], pos: shared.Vec{X: x, Y: y}, p1: m[4], p2: ""})
		} else if m := betRe.FindStringSubmatch(line); m != nil {

			out = append(out, instruction{op: "bet", id: m[1], pos: shared.Zero, p1: m[2], p2: m[3]})
		}
	}

	return out
}

func locate(id string, ins map[string]instruction) shared.Vec {
	in := ins[id]

	if in.op == "at" {
		return in.pos
	}

	if in.op == "rel" {
		return locate(in.p1, ins).Add(in.pos)
	}

	if in.op == "bet" {
		p1 := locate(in.p1, ins)
		d := locate(in.p2, ins).Sub(p1).Sdiv(2)
		return p1.Add(d)
	}

	return shared.Zero
}

func Star1(input string) (any, error) {
	ins := parse(input)
	insMap := map[string]instruction{}
	for _, in := range ins {
		insMap[in.id] = in
	}
	target := locate("SHOVEL", insMap)
	return fmt.Sprintf("%v,%v", target.X, target.Y), nil
}

func Star2(input string) (any, error) {
	return nil, nil
}
