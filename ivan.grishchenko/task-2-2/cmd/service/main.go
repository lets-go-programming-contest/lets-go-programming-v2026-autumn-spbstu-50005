package main

import (
	"container/heap"
	"errors"
	"fmt"
)

var errEmptyHeap = errors.New("heap is empty")

type MinHeap []int

func (h *MinHeap) Len() int {
	return len(*h)
}

func (h *MinHeap) Less(i, j int) bool {
	return (*h)[i] < (*h)[j]
}

func (h *MinHeap) Swap(i, j int) {
	(*h)[i], (*h)[j] = (*h)[j], (*h)[i]
}

func (h *MinHeap) Push(x any) {
	val, ok := x.(int)
	if !ok {
		return
	}

	*h = append(*h, val)
}

func (h *MinHeap) Pop() any {
	old := *h
	length := len(old)

	if length == 0 {
		return nil
	}

	item := old[length-1]
	*h = old[:length-1]

	return item
}

func run() error {
	var count int
	if _, err := fmt.Scan(&count); err != nil {
		return fmt.Errorf("read count: %w", err)
	}

	minHeap := &MinHeap{}
	heap.Init(minHeap)

	for range count {
		var value int
		if _, err := fmt.Scan(&value); err != nil {
			return fmt.Errorf("read value: %w", err)
		}

		heap.Push(minHeap, value)
	}

	var limit int
	if _, err := fmt.Scan(&limit); err != nil {
		return fmt.Errorf("read limit: %w", err)
	}

	for minHeap.Len() > limit {
		heap.Pop(minHeap)
	}

	if minHeap.Len() == 0 {
		return fmt.Errorf("%w", errEmptyHeap)
	}

	fmt.Println((*minHeap)[0])

	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Println("error:", err)
	}
}
