package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decorationPrefix = "decorated: "
	skipDecoration   = "no decorator"
	skipMultiplexing = "no multiplexer"
)

var (
	errDecorating = errors.New("can't be decorated")
	errNoOutputs  = errors.New("separator has no output channels")
)

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	for {
		data, ok := read(ctx, input)
		if !ok {
			return nil
		}

		if strings.Contains(data, skipDecoration) {
			return errDecorating
		}

		if !strings.HasPrefix(data, decorationPrefix) {
			data = decorationPrefix + data
		}

		if !write(ctx, output, data) {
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
		data, ok := read(ctx, input)
		if !ok || !write(ctx, outputs[next], data) {
			return nil
		}

		next = (next + 1) % len(outputs)
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var readers sync.WaitGroup

	readers.Add(len(inputs))

	for _, input := range inputs {
		go func(source <-chan string) {
			defer readers.Done()
			forward(ctx, source, output)
		}(input)
	}

	readers.Wait()

	return nil
}

func forward(ctx context.Context, input <-chan string, output chan<- string) {
	for {
		data, ok := read(ctx, input)
		if !ok {
			return
		}

		if strings.Contains(data, skipMultiplexing) {
			continue
		}

		if !write(ctx, output, data) {
			return
		}
	}
}

func read(ctx context.Context, input <-chan string) (string, bool) {
	select {
	case <-ctx.Done():
		return "", false
	case data, open := <-input:
		return data, open
	}
}

func write(ctx context.Context, output chan<- string, data string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- data:
		return true
	}
}
