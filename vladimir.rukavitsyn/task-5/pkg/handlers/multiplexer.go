package handlers

import (
	"context"
	"strings"
	"sync"
)

const noMultiplexerMark = "no multiplexer"

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var waitGroup sync.WaitGroup

	for _, source := range inputs {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			forward(ctx, source, output)
		}()
	}

	waitGroup.Wait()

	return nil
}

func forward(ctx context.Context, source chan string, output chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case value, open := <-source:
			if !open {
				return
			}

			if strings.Contains(value, noMultiplexerMark) {
				continue
			}

			if !push(ctx, output, value) {
				return
			}
		}
	}
}
