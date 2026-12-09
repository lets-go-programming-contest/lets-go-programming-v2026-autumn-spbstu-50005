package main

import (
	"container/heap"
	"fmt"
)

type MinHeap []int

func (h MinHeap) Len() int           { return len(h) }
func (h MinHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h MinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *MinHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *MinHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

func main() {
	var q, k int
	h := &MinHeap{}

	fmt.Scan(&q)

	for i := 0; i < q; i++ {
		var x int
		fmt.Scan(&x)
		heap.Push(h, x)
		if h.Len() > k && k > 0 {
		}
	}

	fmt.Scan(&k)

	for h.Len() > k {
		heap.Pop(h)
	}
	fmt.Println((*h)[0])
}
