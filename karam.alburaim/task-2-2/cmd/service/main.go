package main

import (
	"bufio"
	"container/heap"
	"errors"
	"fmt"
	"io"
	"os"
)

var (
	errInvalidCount    = errors.New("dish count must be positive")
	errInvalidPosition = errors.New("preference position is out of range")
	errUnexpectedValue = errors.New("rating heap accepts only int values")
)

type ratingHeap struct {
	values []int
}

func (h *ratingHeap) Len() int {
	return len(h.values)
}

func (h *ratingHeap) Less(i, j int) bool {
	return h.values[i] < h.values[j]
}

func (h *ratingHeap) Swap(i, j int) {
	h.values[i], h.values[j] = h.values[j], h.values[i]
}

func (h *ratingHeap) Push(item any) {
	rating, ok := item.(int)
	if !ok {
		panic(errUnexpectedValue)
	}

	h.values = append(h.values, rating)
}

func (h *ratingHeap) Pop() any {
	last := len(h.values) - 1
	rating := h.values[last]
	h.values = h.values[:last]

	return rating
}

func main() {
	err := run(bufio.NewReader(os.Stdin))
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(input io.Reader) error {
	ratings, position, err := readInput(input)
	if err != nil {
		return err
	}

	choice, err := kthPreferred(ratings, position)
	if err != nil {
		return err
	}

	fmt.Println(choice)

	return nil
}

func readInput(input io.Reader) ([]int, int, error) {
	var count int

	_, err := fmt.Fscan(input, &count)
	if err != nil {
		return nil, 0, fmt.Errorf("read dish count: %w", err)
	}

	if count < 1 {
		return nil, 0, errInvalidCount
	}

	ratings := make([]int, count)

	for index := range ratings {
		_, err = fmt.Fscan(input, &ratings[index])
		if err != nil {
			return nil, 0, fmt.Errorf("read rating %d: %w", index+1, err)
		}
	}

	var position int

	_, err = fmt.Fscan(input, &position)
	if err != nil {
		return nil, 0, fmt.Errorf("read preference position: %w", err)
	}

	return ratings, position, nil
}

func kthPreferred(ratings []int, position int) (int, error) {
	if position < 1 || position > len(ratings) {
		return 0, errInvalidPosition
	}

	best := &ratingHeap{values: make([]int, 0, position)}

	for _, rating := range ratings {
		if best.Len() < position {
			heap.Push(best, rating)

			continue
		}

		if rating > best.values[0] {
			best.values[0] = rating
			heap.Fix(best, 0)
		}
	}

	return best.values[0], nil
}
