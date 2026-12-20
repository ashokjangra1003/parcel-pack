package main

import (
	"fmt"
	"sort"
)

type Input struct {
	Weights  []int `json:"weights"`
	Capacity int   `json:"capacity"`
}

// Pack groups package weights into shipping boxes with a fixed weight limit.
func Pack(in Input) ([][]int, error) {
	var zero [][]int
	if in.Capacity <= 0 {
		return zero, fmt.Errorf("invalid capacity")
	}
	w := append([]int(nil), in.Weights...)
	sort.Sort(sort.Reverse(sort.IntSlice(w)))
	boxes := [][]int{}
	left := []int{}
	for _, x := range w {
		if x < 1 || x > in.Capacity {
			return zero, fmt.Errorf("cannot pack weight %d", x)
		}
		i := 0
		for i < len(left) && left[i] < x {
			i++
		}
		if i == len(left) {
			left = append(left, in.Capacity)
			boxes = append(boxes, []int{})
		}
		left[i] -= x
		boxes[i] = append(boxes[i], x)
	}
	return boxes, nil
}
