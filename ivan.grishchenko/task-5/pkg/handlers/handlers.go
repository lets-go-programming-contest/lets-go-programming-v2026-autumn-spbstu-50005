package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	prefixStr        = "decorated: "
	noDecoratorTag   = "no decorator"
	noMultiplexerTag = "no multiplexer"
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
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, noDecoratorTag) {
				return ErrCantBeDecorated
			}

			if !strings.HasPrefix(data, prefixStr) {
				data = prefixStr + data
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- data:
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

	idx := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			target := outputs[idx%len(outputs)]
			idx++

			select {
			case <-ctx.Done():
				return nil
			case target <- data:
			}
		}
	}
}

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	if len(inputs) == 0 {
		return nil
	}

	var waitGroup sync.WaitGroup

	for _, inCh := range inputs {
		waitGroup.Add(1)

		go func(srcCh chan string) {
			defer waitGroup.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case data, ok := <-srcCh:
					if !ok {
						return
					}

					if strings.Contains(data, noMultiplexerTag) {
						continue
					}

					select {
					case <-ctx.Done():
						return
					case output <- data:
					}
				}
			}
		}(inCh)
	}

	waitGroup.Wait()

	return nil
}
