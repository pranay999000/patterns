package main

import (
	"fmt"
	"sort"
)

type SortStrategy interface {
	Sort([]int) []int
}

type IncreasingOrder struct{}

func (io IncreasingOrder) Sort(arr []int) []int {
	sort.Slice(arr, func(i, j int) bool {
		return arr[i] < arr[j]
	})

	return arr
}

type DecreasingOrder struct{}

func (do DecreasingOrder) Sort(arr []int) []int {
	sort.Slice(arr, func(i, j int) bool {
		return arr[i] > arr[j]
	})

	return arr
}

type Sorter struct {
	strategy SortStrategy
}

func (s *Sorter) Sort(arr []int) []int {
	return s.strategy.Sort(arr)
}

func main() {
	arr := []int{1, 3, 2, 4, 6, 5}

	sorter := &Sorter{strategy: IncreasingOrder{}}
	sorter.Sort(arr)

	fmt.Println(arr)

	sorter.strategy = DecreasingOrder{}
	sorter.Sort(arr)

	fmt.Println(arr)
}