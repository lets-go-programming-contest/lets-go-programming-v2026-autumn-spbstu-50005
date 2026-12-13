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

	var waitGroup sync.WaitGroup

	for _, channel := range inputs {
		waitGroup.Add(1)

		go func(inputChan chan string) {
			defer waitGroup.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case data, ok := <-inputChan:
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
		}(channel)
	}

	waitGroup.Wait()

	return nil
}
