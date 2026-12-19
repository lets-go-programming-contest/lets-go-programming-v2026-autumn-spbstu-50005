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

var ErrCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(
	ctx context.Context,
	input chan string,
	output chan string,
) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case item, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(item, noDecorator) {
				return ErrCantBeDecorated
			}

			if !strings.HasPrefix(item, decoratorPrefix) {
				item = decoratorPrefix + item
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- item:
			}
		}
	}
}

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	if len(outputs) == 0 {
		return nil
	}

	counter := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case item, ok := <-input:
			if !ok {
				return nil
			}

			target := outputs[counter%len(outputs)]
			counter++

			select {
			case <-ctx.Done():
				return nil
			case target <- item:
			}
		}
	}
}

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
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
		select {
		case <-ctx.Done():
			return
		case item, ok := <-input:
			if !ok {
				return
			}

			if strings.Contains(item, noMultiplexer) {
				continue
			}

			select {
			case <-ctx.Done():
				return
			case output <- item:
			}
		}
	}
}
