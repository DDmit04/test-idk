package main

import (
	"fmt"
	"maps"
	"slices"
)

func substructSlices(base []int, sub []int) ([]int, bool) {
	baseMap := make(map[int]int, len(base))
	for i, str := range base {
		baseMap[str] = i
	}
	for _, str := range sub {
		delete(baseMap, str)
	}

	keys := slices.Collect(maps.Keys(baseMap))
	slices.SortFunc(keys, func(a, b int) int {
		if baseMap[a] < baseMap[b] {
			return -1
		}
		if baseMap[a] > baseMap[b] {
			return 1
		}
		return 0
	})
	return keys, len(keys) > 0
}

func main() {
	slice1 := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	slice2 := []int{2, 4, 6, 8, 9}
	diff, intersects := substructSlices(slice1, slice2)
	fmt.Println(fmt.Sprintf("%v, %v", intersects, diff))
}
