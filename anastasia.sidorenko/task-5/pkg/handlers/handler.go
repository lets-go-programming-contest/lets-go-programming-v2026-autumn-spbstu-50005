package handlers

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

func PrefixDecoratorFunc(ctx context.Context,
	input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():

			return ctx.Err()

		case data, ok := <-input:
			if !ok {

				return nil
			}

			if strings.Contains(data, "no decorator") {

				return fmt.Errorf("can't be decorated")
			}

			if !strings.HasPrefix(data, "decorated: ") {
				data = "decorated: " + data
			}

			select {
			case <-ctx.Done():

				return ctx.Err()
			case output <- data:
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string,
	outputs []chan string) error {
	if len(outputs) == 0 {

		return fmt.Errorf("no outputs channels")
	}

	index := 0

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case data, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			case outputs[index] <- data:
				index = (index + 1) % len(outputs)
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	merged := make(chan string)

	var wg sync.WaitGroup
	for _, input := range inputs {
		wg.Add(1)

		go func(input chan string) {
			defer wg.Done()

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
		}(input)
	}

	done := make(chan struct{})

	go func() {
		wg.Wait()
		close(done)
		close(merged)
	}()

	for {
		select {
		case <-ctx.Done():
			<-done

			return ctx.Err()
		case data, ok := <-merged:
			if !ok {

				return nil
			}

			if strings.Contains(data, "no multiplexer") {
				continue
			}

			select {
			case <-ctx.Done():
				<-done
				return ctx.Err()
			case output <- data:
			}
		}
	}
}
