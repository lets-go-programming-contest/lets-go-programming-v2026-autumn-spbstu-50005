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

	var wg sync.WaitGroup

	for _, ch := range inputs {
		wg.Add(1)

		go func(src chan string) {
			defer wg.Done()
			pipeInput(ctx, src, output)
		}(ch)
	}

	wg.Wait()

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
