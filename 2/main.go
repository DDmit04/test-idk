package main

import (
	"fmt"
	"math/rand"
	"slices"
)

func sliceExample(arr []int) []int {
	res := make([]int, 0, len(arr))
	for i, v := range arr {
		value := arr[i]
		if value%2 == 0 {
			res = append(res, v)
		}
	}
	return res
}

func addElements(arr []int, newElem int) []int {
	return append(arr, newElem)
}

func genArr(arrLen int) []int {
	maxRand := 100
	arr := make([]int, 0, arrLen)
	for i := 0; i < arrLen; i++ {
		arr = append(arr, rand.Intn(maxRand))
	}
	return arr
}

func copySlice(arr []int) []int {
	return append([]int{}, arr...)
}

func removeElement(arr []int, index int) []int {
	if len(arr) == 0 {
		return arr
	}
	cop := copySlice(arr)
	for index < 0 {
		index = len(arr) + index
	}
	return slices.Delete(cop, index, index+1)
}

func main() {
	arr := genArr(0)
	fmt.Println(fmt.Sprintf("Original before:\n %v", arr))

	evenArr := sliceExample(arr)
	fmt.Println(fmt.Sprintf("Only even before:\n %v", evenArr))

	newArr := addElements(arr, 5)
	fmt.Println(fmt.Sprintf("Add element before:\n %v", newArr))

	arrCopy := copySlice(arr)
	fmt.Println(fmt.Sprintf("Copy before:\n %v", arrCopy))
	fmt.Println("-------------------------------")

	deletedArr := removeElement(arr, 0)

	fmt.Println(fmt.Sprintf("Original:\n %v", arr))
	fmt.Println(fmt.Sprintf("Only even:\n %v", evenArr))
	fmt.Println(fmt.Sprintf("Add element 10:\n %v", newArr))
	fmt.Println(fmt.Sprintf("Copy:\n %v", arrCopy))
	fmt.Println(fmt.Sprintf("Delete:\n %v", deletedArr))

}
