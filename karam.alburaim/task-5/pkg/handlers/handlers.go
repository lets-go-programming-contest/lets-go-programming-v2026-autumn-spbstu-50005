package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

const (
	decoratedPrefix     = "decorated: "
	noDecoratorMarker   = "no decorator"
	noMultiplexerMarker = "no multiplexer"
)

var (
	ErrCantBeDecorated = errors.New("can't be decorated")
	ErrNoOutputs       = errors.New("no output channels")
)

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		data, open := receive(ctx, input)
		if !open {
			return nil
		}

		if strings.Contains(data, noDecoratorMarker) {
			return fmt.Errorf("%w: %q", ErrCantBeDecorated, data)
		}

		if !strings.HasPrefix(data, decoratedPrefix) {
			data = decoratedPrefix + data
		}

		if !send(ctx, output, data) {
			return nil
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return ErrNoOutputs
	}

	for next := 0; ; next = (next + 1) % len(outputs) {
		data, open := receive(ctx, input)
		if !open {
			return nil
		}

		if !send(ctx, outputs[next], data) {
			return nil
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var waitGroup sync.WaitGroup

	for _, input := range inputs {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			forward(ctx, input, output)
		}()
	}

	waitGroup.Wait()

	return nil
}

func forward(ctx context.Context, input chan string, output chan string) {
	for {
		data, open := receive(ctx, input)
		if !open {
			return
		}

		if strings.Contains(data, noMultiplexerMarker) {
			continue
		}

		if !send(ctx, output, data) {
			return
		}
	}
}

func receive(ctx context.Context, input chan string) (string, bool) {
	select {
	case <-ctx.Done():
		return "", false
	case data, open := <-input:
		return data, open
	}
}

func send(ctx context.Context, output chan string, data string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- data:
		return true
	}
}
