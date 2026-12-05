package conveyer

import (
	"context"
	"fmt"
	"sync"
)

const (
	undefined string = "undefined"
)

type Conveyer interface {
	RegisterDecorator(
		fn func(ctx context.Context, input chan string, output chan string) error,
		input string,
		output string,
	)
	RegisterMultiplexer(
		fn func(ctx context.Context, inputs []chan string, output chan string) error,
		inputs []string,
		output string,
	)
	RegisterSeparator(
		fn func(ctx context.Context, input chan string, outputs []chan string) error,
		input string,
		outputs []string,
	)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type conveyer struct {
	channels map[string]chan string
	size     int
	handlers []func(context.Context) error
}

func New(size int) Conveyer {
	return &conveyer{
		channels: make(map[string]chan string),
		size:     size,
		handlers: nil,
	}
}

func (c *conveyer) getChannels(name string) chan string {
	ch, ok := c.channels[name]
	if !ok {
		ch = make(chan string, c.size)
		c.channels[name] = ch
	}

	return ch
}

func (c *conveyer) Send(input string, data string) error {
	ch, ok := c.channels[input]
	if !ok {

		return fmt.Errorf("chan not found")
	}
	ch <- data

	return nil
}

func (c *conveyer) Recv(output string) (string, error) {
	ch, ok := c.channels[output]
	if !ok {

		return "", fmt.Errorf("chan not found")
	}
	data, ok := <-ch
	if !ok {

		return undefined, nil
	}

	return data, nil
}

func (c *conveyer) RegisterDecorator(fn func(ctx context.Context,
	input chan string, output chan string) error,
	input string,
	output string,
) {
	inputCh := c.getChannels(input)
	outputCh := c.getChannels(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {

		return fn(ctx, inputCh, outputCh)
	})
}

func (c *conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inputChs := make([]chan string, len(inputs))
	for i, name := range inputs {
		inputChs[i] = c.getChannels(name)
	}
	outputCh := c.getChannels(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {

		return fn(ctx, inputChs, outputCh)
	})
}

func (c *conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inputCh := c.getChannels(input)
	outputChs := make([]chan string, len(outputs))
	for i, name := range outputs {
		outputChs[i] = c.getChannels(name)
	}
	c.handlers = append(c.handlers, func(ctx context.Context) error {

		return fn(ctx, inputCh, outputChs)
	})
}

func (c *conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var wg sync.WaitGroup
	errCh := make(chan error, len(c.handlers))

	for _, handler := range c.handlers {
		wg.Add(1)

		go func(handler func(context.Context) error) {
			defer wg.Done()

			err := handler(runCtx)

			if err != nil {
				errCh <- err
				cancel()
			}
		}(handler)
	}

	done := make(chan struct{})

	go func() {
		wg.Wait()
		close(done)
	}()

	var runError error

	select {
	case <-ctx.Done():
		runError = ctx.Err()
	case err := <-errCh:
		runError = err
	case <-done:
	}

	cancel()

	<-done

	if runError == nil {
		select {
		case err := <-errCh:
			runError = err
		default:
		}
	}

	for _, ch := range c.channels {
		close(ch)
	}

	return runError
}
