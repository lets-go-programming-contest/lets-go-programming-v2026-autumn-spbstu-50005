package handlers

import (
	"context"
	"strings"
	"sync"
)

const skipMultiplexerTag = "no multiplexer"

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		return nil
	}

	var waitGroup sync.WaitGroup

	for _, channel := range inputs {
		waitGroup.Add(1)

		go func(src chan string) {
			defer waitGroup.Done()
			pipeInput(ctx, src, output)
		}(channel)
	}

	waitGroup.Wait()

	return nil
}

func pipeInput(ctx context.Context, src chan string, dst chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case item, ok := <-src:
			if !ok {
				return
			}

			if strings.Contains(item, skipMultiplexerTag) {
				continue
			}

			select {
			case <-ctx.Done():
				return
			case dst <- item:
			}
		}
	}
}
