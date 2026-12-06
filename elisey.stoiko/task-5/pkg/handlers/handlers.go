package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

const decoratorPrefix = "decorated: "

var (
	ErrCantDecorate = errors.New("can't be decorated")
	ErrEmptyChannel = errors.New("empty channel")
)

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("prefix decorator: %w", ctx.Err())
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, "no decorator") {
				return ErrCantDecorate
			}

			if !strings.HasPrefix(data, decoratorPrefix) {
				data = decoratorPrefix + data
			}

			select {
			case <-ctx.Done():
				return fmt.Errorf("prefix decorator: %w", ctx.Err())
			case output <- data:
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	size := len(outputs)
	if size == 0 {
		return ErrEmptyChannel
	}

	sent := 0

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("separator: %w", ctx.Err())
		case data, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case <-ctx.Done():
				return fmt.Errorf("separator: %w", ctx.Err())
			case outputs[sent%size] <- data:
			}

			sent++
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var waitGroup sync.WaitGroup

	waitGroup.Add(len(inputs))

	for _, inputChannel := range inputs {
		go func(inputChannel <-chan string) {
			defer waitGroup.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case value, channelOpen := <-inputChannel:
					if !channelOpen {
						return
					}

					if strings.Contains(value, "no multiplexer") {
						continue
					}

					select {
					case <-ctx.Done():
						return
					case output <- value:
					}
				}
			}
		}(inputChannel)
	}

	waitGroup.Wait()

	if err := ctx.Err(); err != nil {
		return fmt.Errorf("multiplexer: %w", err)
	}

	return nil
}
