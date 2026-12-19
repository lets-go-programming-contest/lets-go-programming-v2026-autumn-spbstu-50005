package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const undefined = "undefined"

var (
	ErrChanNotFound   = errors.New("chan not found")
	ErrConveyerClosed = errors.New("conveyer is closed")
)

type Conveyer interface {
	RegisterDecorator(
		handlerFunc func(ctx context.Context, input chan string, output chan string) error,
		input string,
		output string,
	)
	RegisterMultiplexer(
		handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
		inputs []string,
		output string,
	)
	RegisterSeparator(
		handlerFunc func(ctx context.Context, input chan string, outputs []chan string) error,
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

func (c *conveyer) ensureChannel(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	channel, exists := c.channels[name]
	if !exists {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *conveyer) register(handlerFunc func(context.Context) error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, handlerFunc)
}

func (c *conveyer) RegisterDecorator(
	handlerFunc func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inCh := c.ensureChannel(input)
	outCh := c.ensureChannel(output)

	c.register(func(ctx context.Context) error {
		return handlerFunc(ctx, inCh, outCh)
	})
}

func (c *conveyer) RegisterMultiplexer(
	handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inChs := make([]chan string, len(inputs))
	for i, name := range inputs {
		inChs[i] = c.ensureChannel(name)
	}

	outCh := c.ensureChannel(output)

	c.register(func(ctx context.Context) error {
		return handlerFunc(ctx, inChs, outCh)
	})
}

func (c *conveyer) RegisterSeparator(
	handlerFunc func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inCh := c.ensureChannel(input)

	outChs := make([]chan string, len(outputs))
	for i, name := range outputs {
		outChs[i] = c.ensureChannel(name)
	}

	c.register(func(ctx context.Context) error {
		return handlerFunc(ctx, inCh, outChs)
	})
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

		return fmt.Errorf("%w: %s", ErrChanNotFound, input)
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
		return "", fmt.Errorf("%w: %s", ErrChanNotFound, output)
	}

	data, ok := <-channel
	if !ok {
		return undefined, nil
	}

	return data, nil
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
				select {
				case errCh <- err:
				default:
				}

				cancel()
			}
		}(handler)
	}

	done := make(chan struct{})

	go func() {
		waitGroup.Wait()
		close(done)
	}()

	var runErr error

	select {
	case <-ctx.Done():
		runErr = nil
	case err := <-errCh:
		runErr = err
	case <-done:
	}

	cancel()
	<-done

	if runErr == nil {
		select {
		case err := <-errCh:
			runErr = err
		default:
		}
	}

	c.closeChannels()

	return runErr
}
