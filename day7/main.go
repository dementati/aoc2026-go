package day7

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/dementati/aoc2026-go/shared"
	"gonum.org/v1/gonum/mat"
)

type instruction struct {
	op  string
	id  string
	pos shared.Vec
	p1  string
	p2  string
}

func (i instruction) coefficients(idx map[string]int) []float64 {
	out := make([]float64, len(idx))

	if i.op == "at" {
		out[idx[i.id]] = 1
	} else if i.op == "rel" {
		out[idx[i.id]] = 1
		out[idx[i.p1]] = -1
	} else {
		out[idx[i.id]] = 1
		out[idx[i.p1]] = -0.5
		out[idx[i.p2]] = -0.5
	}

	return out
}

func buildCoefficientMatrix(idx map[string]int, ins []instruction) []float64 {
	data := []float64{}
	for _, in := range ins {
		data = append(data, in.coefficients(idx)...)
	}
	return data
}

func buildConstantMatrix(ins []instruction) []float64 {
	data := []float64{}
	for _, in := range ins {
		data = append(data, in.pos.Factors()...)
	}
	return data
}

func buildIdx(ins []instruction) map[string]int {
	out := map[string]int{}
	i := 0
	for _, in := range ins {
		if _, ok := out[in.id]; !ok {
			out[in.id] = i
			i++
		}

		if _, ok := out[in.p1]; in.p1 != "" && !ok {
			out[in.p1] = i
			i++
		}

		if _, ok := out[in.p2]; in.p2 != "" && !ok {
			out[in.p2] = i
			i++
		}
	}

	return out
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
	ins := parse(input)
	idx := buildIdx(ins)

	A := mat.NewDense(len(ins), len(idx), buildCoefficientMatrix(idx, ins))
	B := mat.NewDense(len(ins), 2, buildConstantMatrix(ins))

	var X mat.Dense
	if err := X.Solve(A, B); err != nil {
		return nil, err
	}

	row := X.RowView(idx["X"])
	return fmt.Sprintf("%v,%v", math.Round(row.AtVec(0)), math.Round(row.AtVec(1))), nil
}
