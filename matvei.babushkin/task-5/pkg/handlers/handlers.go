package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const prefix = "decorated: "

var (
	errCannotDecorate = errors.New("can't be decorated")
	errNoOutputs      = errors.New("no output channels")
)

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		data, ok := receive(ctx, input)
		if !ok {
			return nil
		}

		if strings.Contains(data, "no decorator") {
			return errCannotDecorate
		}

		if !strings.HasPrefix(data, prefix) {
			data = prefix + data
		}

		if !send(ctx, output, data) {
			return nil
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoOutputs
	}

	next := 0

	for {
		data, ok := receive(ctx, input)
		if !ok || !send(ctx, outputs[next], data) {
			return nil
		}

		next = (next + 1) % len(outputs)
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var readers sync.WaitGroup

	readers.Add(len(inputs))

	for _, input := range inputs {
		go func() {
			defer readers.Done()
			forward(ctx, input, output)
		}()
	}

	readers.Wait()

	return nil
}

func forward(ctx context.Context, input <-chan string, output chan<- string) {
	for {
		data, ok := receive(ctx, input)
		if !ok {
			return
		}

		if strings.Contains(data, "no multiplexer") {
			continue
		}

		if !send(ctx, output, data) {
			return
		}
	}
}

func receive(ctx context.Context, input <-chan string) (string, bool) {
	if ctx.Err() != nil {
		return "", false
	}

	select {
	case <-ctx.Done():
		return "", false
	case data, ok := <-input:
		return data, ok
	}
}

func send(ctx context.Context, output chan<- string, data string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- data:
		return true
	}
}
