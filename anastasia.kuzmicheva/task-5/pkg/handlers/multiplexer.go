package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const noMultiplexerFlag = "no multiplexer"

var errNoInputChannels = errors.New("no input channels")

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		return errNoInputChannels
	}

	var wg sync.WaitGroup

	for _, ch := range inputs {
		wg.Add(1)

		go func(in chan string) {
			defer wg.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case data, ok := <-in:
					if !ok {
						return
					}

					if strings.Contains(data, noMultiplexerFlag) {
						continue
					}

					select {
					case <-ctx.Done():
						return
					case output <- data:
					}
				}
			}
		}(ch)
	}

	wg.Wait()

	return nil
}
