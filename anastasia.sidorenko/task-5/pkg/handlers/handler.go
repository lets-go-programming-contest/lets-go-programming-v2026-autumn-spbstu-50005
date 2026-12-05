package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

var (
	ErrCanNotBeDecorated = errors.New("can't be decorated")
	ErrNoOutputChannels  = errors.New("no outputs channels")
)

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("context done: %w", ctx.Err())
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, "no decorator") {
				return ErrCanNotBeDecorated
			}

			if !strings.HasPrefix(data, "decorated: ") {
				data = "decorated: " + data
			}

			select {
			case <-ctx.Done():
				return fmt.Errorf("context done: %w", ctx.Err())
			case output <- data:
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return ErrNoOutputChannels
	}

	index := 0

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("context done: %w", ctx.Err())
		case data, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case <-ctx.Done():
				return fmt.Errorf("context done: %w", ctx.Err())
			case outputs[index] <- data:
				index = (index + 1) % len(outputs)
			}
		}
	}
}

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	merged := make(chan string)
	done := make(chan struct{})

	var waitGroup sync.WaitGroup

	for _, input := range inputs {
		waitGroup.Add(1)

		go func(input chan string) {
			defer waitGroup.Done()

			forwardInput(ctx, input, merged)
		}(input)
	}

	go func() {
		waitGroup.Wait()
		close(merged)
		close(done)
	}()

	return forwardMerged(ctx, merged, done, output)
}

func forwardInput(
	ctx context.Context,
	input chan string,
	merged chan string,
) {
	for {
		select {
		case <-ctx.Done():
			return
		case data, ok := <-input:
			if !ok {
				return
			}

			select {
			case <-ctx.Done():
				return
			case merged <- data:
			}
		}
	}
}

func forwardMerged(
	ctx context.Context,
	merged chan string,
	done chan struct{},
	output chan string,
) error {
	for {
		select {
		case <-ctx.Done():
			<-done

			return fmt.Errorf("multiplexer cancelled: %w", ctx.Err())
		case data, ok := <-merged:
			if !ok {
				<-done

				return nil
			}

			if strings.Contains(data, "no multiplexer") {
				continue
			}

			select {
			case <-ctx.Done():
				<-done

				return fmt.Errorf("multiplexer cancelled: %w", ctx.Err())
			case output <- data:
			}
		}
	}
}
