package handlers

import (
	"context"
	"errors"
	"sync"
)

const (
	decoratorPrefix = "decorated: "
	bannedDecorator = "no decorator"
	bannedMultiplex = "no multiplexer"
)

var (
	ErrCantBeDecorated = errors.New("can't be decorated")
	ErrNoInputs        = errors.New("multiplexer has no input channels")
	ErrNoOutputs       = errors.New("separator has no output channels")
)

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if hasBannedWord(data, bannedDecorator) {
				return ErrCantBeDecorated
			}

			if !trySend(ctx, output, ensurePrefix(data, decoratorPrefix)) {
				return nil
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return ErrNoOutputs
	}

	pos := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if !trySend(ctx, outputs[pos%len(outputs)], data) {
				return nil
			}

			pos++
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		return ErrNoInputs
	}

	var waitGroup sync.WaitGroup

	waitGroup.Add(len(inputs))

	for _, inputChannel := range inputs {
		go func(source chan string) {
			defer waitGroup.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case data, ok := <-source:
					if !ok {
						return
					}

					if hasBannedWord(data, bannedMultiplex) {
						continue
					}

					if !trySend(ctx, output, data) {
						return
					}
				}
			}
		}(inputChannel)
	}

	waitGroup.Wait()

	return nil
}
