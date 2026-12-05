package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const (
	undefined string = "undefined"
)

var ErrChanNotFound = errors.New("chan not found")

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

func New(size int) *conveyer {
	return &conveyer{
		channels: make(map[string]chan string),
		size:     size,
		handlers: nil,
	}
}

func (c *conveyer) getChannels(name string) chan string {
	channel, exists := c.channels[name]
	if !exists {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *conveyer) Send(input string, data string) error {
	channel, exists := c.channels[input]
	if !exists {
		return fmt.Errorf("%w", ErrChanNotFound)
	}
	channel <- data

	return nil
}

func (c *conveyer) Recv(output string) (string, error) {
	channel, exists := c.channels[output]
	if !exists {
		return "", fmt.Errorf("%w", ErrChanNotFound)
	}

	data, ok := <-channel
	if !ok {
		return undefined, nil
	}

	return data, nil
}

func (c *conveyer) RegisterDecorator(handlerFunc func(ctx context.Context,
	input chan string, output chan string) error,
	input string,
	output string,
) {
	inputCh := c.getChannels(input)
	outputCh := c.getChannels(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inputCh, outputCh)
	})
}

func (c *conveyer) RegisterMultiplexer(
	handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inputChs := make([]chan string, len(inputs))
	for i, name := range inputs {
		inputChs[i] = c.getChannels(name)
	}

	outputCh := c.getChannels(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inputChs, outputCh)
	})
}

func (c *conveyer) RegisterSeparator(
	handlerFunc func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inputCh := c.getChannels(input)
	outputChs := make([]chan string, len(outputs))

	for i, name := range outputs {
		outputChs[i] = c.getChannels(name)
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inputCh, outputChs)
	})
}

func (c *conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var waitGroup sync.WaitGroup

	errCh := make(chan error, len(c.handlers))

	for _, handler := range c.handlers {
		waitGroup.Add(1)

		go func(handlerFunc func(context.Context) error) {
			defer waitGroup.Done()

			err := handlerFunc(runCtx)

			if err != nil {
				errCh <- err
				cancel()
			}
		}(handler)
	}

	done := make(chan struct{})

	go func() {
		waitGroup.Wait()
		close(done)
	}()

	var runError error

	select {
	case <-ctx.Done():
		runError = fmt.Errorf("context done: %w", ctx.Err())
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

	for _, channel := range c.channels {
		close(channel)
	}

	return runError
}
