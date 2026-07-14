package main

import (
	"slices"
	"sort"
	"testing"
)

func Test_processNums(t *testing.T) {
	tests := []struct {
		name    string
		inNums  []int
		outNums []float64
	}{
		{
			name:    "process nums",
			inNums:  []int{1, 2, 3},
			outNums: []float64{1, 8, 27},
		},
		{
			name:    "process no nums",
			inNums:  []int{},
			outNums: []float64{},
		},
		{
			name:    "process one num",
			inNums:  []int{2},
			outNums: []float64{8},
		},
		{
			name:    "process negative num",
			inNums:  []int{-3},
			outNums: []float64{-27},
		},
		{
			name:    "process negative zero",
			inNums:  []int{0},
			outNums: []float64{0},
		},
	}
	for _, tCase := range tests {
		t.Run(tCase.name, func(t *testing.T) {

			inChannel := make(chan int)
			go func() {
				defer close(inChannel)
				for _, val := range tCase.inNums {
					inChannel <- val
				}
			}()

			outChannel := make(chan float64)

			go processNums(inChannel, outChannel)

			var res []float64
			for val := range outChannel {
				res = append(res, val)
			}

			sort.Float64s(res)
			sort.Float64s(tCase.outNums)
			if !slices.Equal(res, tCase.outNums) {
				t.Errorf("processNums() = %v, want %v", tCase.outNums, res)
			}
		})
	}
}
