package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decoratorPrefix = "decorated: "
	noDecorator     = "no decorator"
	noMultiplexer   = "no multiplexer"
)

var (
	ErrCantBeDecorated = errors.New("can't be decorated")
	ErrNoInputs        = errors.New("multiplexer has no input channels")
	ErrNoOutputs       = errors.New("separator has no output channels")
)

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, open := <-input:
			if !open {
				return nil
			}

			if strings.Contains(data, noDecorator) {
				return ErrCantBeDecorated
			}

			if !strings.HasPrefix(data, decoratorPrefix) {
				data = decoratorPrefix + data
			}

			if !send(ctx, output, data) {
				return nil
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return ErrNoOutputs
	}

	counter := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, open := <-input:
			if !open {
				return nil
			}

			if !send(ctx, outputs[counter%len(outputs)], data) {
				return nil
			}

			counter++
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		return ErrNoInputs
	}

	var waitGroup sync.WaitGroup

	waitGroup.Add(len(inputs))

	for _, input := range inputs {
		go func(source chan string) {
			defer waitGroup.Done()

			forward(ctx, source, output)
		}(input)
	}

	waitGroup.Wait()

	return nil
}

func forward(ctx context.Context, source chan string, output chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case data, open := <-source:
			if !open {
				return
			}

			if strings.Contains(data, noMultiplexer) {
				continue
			}

			if !send(ctx, output, data) {
				return
			}
		}
	}
}

func send(ctx context.Context, channel chan string, data string) bool {
	select {
	case <-ctx.Done():
		return false
	case channel <- data:
		return true
	}
}
