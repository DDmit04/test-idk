package main

import (
	"fmt"
	"maps"
	"slices"
)

func substructSlices(base []string, sub []string) []string {
	baseMap := make(map[string]int, len(base))
	for i, str := range base {
		baseMap[str] = i
	}
	for _, str := range sub {
		delete(baseMap, str)
	}

	keys := slices.Collect(maps.Keys(baseMap))
	slices.SortFunc(keys, func(a, b string) int {
		if baseMap[a] < baseMap[b] {
			return -1
		}
		if baseMap[a] > baseMap[b] {
			return 1
		}
		return 0
	})

	return keys
}

func main() {
	slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
	slice2 := []string{"banana", "date", "fig"}
	diff := substructSlices(slice1, slice2)
	fmt.Println(diff)
}
