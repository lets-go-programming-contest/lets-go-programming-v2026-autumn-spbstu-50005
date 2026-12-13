package handlers

import "context"

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	for counter := 0; ; counter++ {
		select {
		case <-ctx.Done():
			return nil
		case value, open := <-input:
			if !open {
				return nil
			}

			if !push(ctx, outputs[counter%len(outputs)], value) {
				return nil
			}
		}
	}
}
