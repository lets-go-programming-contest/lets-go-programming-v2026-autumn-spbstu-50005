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
		case msg, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(msg, noDecorator) {
				return ErrCantBeDecorated
			}

			if !strings.HasPrefix(msg, decoratorPrefix) {
				msg = decoratorPrefix + msg
			}

			if !sendString(ctx, output, msg) {
				return nil
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return ErrNoOutputs
	}

	idx := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case msg, ok := <-input:
			if !ok {
				return nil
			}

			target := outputs[idx%len(outputs)]
			idx++

			if !sendString(ctx, target, msg) {
				return nil
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		return ErrNoInputs
	}

	var waitGroup sync.WaitGroup

	for _, channel := range inputs {
		waitGroup.Add(1)

		go func(src chan string) {
			defer waitGroup.Done()
			pipeStream(ctx, src, output)
		}(channel)
	}

	waitGroup.Wait()

	return nil
}

func pipeStream(ctx context.Context, src chan string, dst chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-src:
			if !ok {
				return
			}

			if strings.Contains(msg, noMultiplexer) {
				continue
			}

			if !sendString(ctx, dst, msg) {
				return
			}
		}
	}
}

func sendString(ctx context.Context, channel chan string, val string) bool {
	select {
	case <-ctx.Done():
		return false
	case channel <- val:
		return true
	}
}
