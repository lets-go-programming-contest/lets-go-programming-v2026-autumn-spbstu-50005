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

var (
	ErrChanNotFound   = errors.New("chan not found")
	ErrNegSize        = errors.New("size cannot be negative")
	ErrConveyerClosed = errors.New("conveyer is closed")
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
	mu       sync.RWMutex
	channels map[string]chan string
	size     int
	handlers []func(context.Context) error
	isClosed bool
	sendWG   sync.WaitGroup
	stopCh   chan struct{}
}

func New(size int) *conveyer {
	if size < 0 {
		size = 0
	}

	return &conveyer{
		mu:       sync.RWMutex{},
		channels: make(map[string]chan string),
		size:     size,
		handlers: nil,
		isClosed: false,
		sendWG:   sync.WaitGroup{},
		stopCh:   make(chan struct{}),
	}
}

func (c *conveyer) getChannels(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	channel, exists := c.channels[name]
	if !exists {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *conveyer) register(fn func(context.Context) error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, fn)
}

func (c *conveyer) Send(input string, data string) error {
	c.mu.RLock()
	if c.isClosed {
		c.mu.RUnlock()

		return ErrConveyerClosed
	}

	channel, exists := c.channels[input]

	if !exists {
		c.mu.RUnlock()

		return fmt.Errorf("%w", ErrChanNotFound)
	}

	c.sendWG.Add(1)
	stopCh := c.stopCh
	c.mu.RUnlock()

	defer c.sendWG.Done()

	select {
	case <-stopCh:
		return ErrConveyerClosed
	case channel <- data:
		return nil
	}
}

func (c *conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, exists := c.channels[output]
	c.mu.RUnlock()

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

	c.register(func(ctx context.Context) error {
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

	c.register(func(ctx context.Context) error {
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

	c.register(func(ctx context.Context) error {
		return handlerFunc(ctx, inputCh, outputChs)
	})
}

func (c *conveyer) closeChannels() {
	c.mu.Lock()
	if !c.isClosed {
		c.isClosed = true
		close(c.stopCh)
	}
	c.mu.Unlock()

	c.sendWG.Wait()

	c.mu.Lock()
	for _, channel := range c.channels {
		close(channel)
	}
	c.mu.Unlock()
}

func (c *conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mu.RLock()
	handlers := make([]func(context.Context) error, len(c.handlers))
	copy(handlers, c.handlers)
	c.mu.RUnlock()

	var waitGroup sync.WaitGroup

	errCh := make(chan error, len(handlers))

	for _, handler := range handlers {
		waitGroup.Add(1)

		go func(handlerFunc func(context.Context) error) {
			defer waitGroup.Done()

			if err := handlerFunc(runCtx); err != nil {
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
		runError = nil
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

	c.closeChannels()

	return runError
}
