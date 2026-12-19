package handlers

import (
	"context"
	"errors"
)

var errNoOutputChannels = errors.New("no output channels")

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoOutputChannels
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
