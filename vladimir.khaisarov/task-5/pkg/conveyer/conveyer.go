package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"golang.org/x/sync/errgroup"
)

const Undefined = "undefined"

var (
	ErrChanNotFound   = errors.New("chan not found")
	ErrConveyerClosed = errors.New("conveyer is closed")
)

type handlerFunc func(ctx context.Context) error

type Conveyer struct {
	handlers []handlerFunc
	channels map[string]chan string
	done     chan struct{}
	mu       sync.RWMutex
	size     int
	sendWG   sync.WaitGroup
	closed   bool
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		handlers: make([]handlerFunc, 0),
		channels: make(map[string]chan string),
		done:     make(chan struct{}),
		mu:       sync.RWMutex{},
		size:     size,
		sendWG:   sync.WaitGroup{},
		closed:   false,
	}
}

func (c *Conveyer) RegisterDecorator(
	decorator func(
		ctx context.Context,
		input chan string,
		output chan string,
	) error,
	input, output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChan := c.getOrCreateChannel(input)
	outputChan := c.getOrCreateChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return decorator(ctx, inputChan, outputChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	multiplexer func(
		ctx context.Context,
		inputs []chan string,
		output chan string,
	) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChans := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inputChans = append(inputChans, c.getOrCreateChannel(name))
	}

	outputChan := c.getOrCreateChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return multiplexer(ctx, inputChans, outputChan)
	})
}

func (c *Conveyer) RegisterSeparator(
	separator func(
		ctx context.Context,
		input chan string,
		outputs []chan string,
	) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChan := c.getOrCreateChannel(input)

	outputChans := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outputChans = append(outputChans, c.getOrCreateChannel(name))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return separator(ctx, inputChan, outputChans)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	defer c.closeChannels()

	handlers := c.getHandlers()
	group, groupCtx := errgroup.WithContext(ctx)

	for _, handler := range handlers {
		group.Go(func() error {
			return handler(groupCtx)
		})
	}

	if err := group.Wait(); err != nil {
		return fmt.Errorf("conveyer failed: %w", err)
	}

	return nil
}

func (c *Conveyer) Send(input, data string) error {
	channel, err := c.acquireSendChannel(input)
	if err != nil {
		return err
	}

	defer c.sendWG.Done()

	select {
	case <-c.done:
		return ErrConveyerClosed
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, exists := c.getChannel(output)
	if !exists {
		return "", ErrChanNotFound
	}

	data, ok := <-channel
	if !ok {
		return Undefined, nil
	}

	return data, nil
}

func (c *Conveyer) acquireSendChannel(input string) (chan string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed {
		return nil, ErrConveyerClosed
	}

	channel, exists := c.channels[input]
	if !exists {
		return nil, ErrChanNotFound
	}

	c.sendWG.Add(1)

	return channel, nil
}

func (c *Conveyer) getHandlers() []handlerFunc {
	c.mu.RLock()
	defer c.mu.RUnlock()

	handlers := make([]handlerFunc, len(c.handlers))
	copy(handlers, c.handlers)

	return handlers
}

func (c *Conveyer) getChannel(name string) (chan string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, exists := c.channels[name]

	return channel, exists
}

func (c *Conveyer) getOrCreateChannel(name string) chan string {
	channel, exists := c.channels[name]
	if exists {
		return channel
	}

	channel = make(chan string, c.size)
	c.channels[name] = channel

	return channel
}

func (c *Conveyer) markClosed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return false
	}

	c.closed = true

	close(c.done)

	return true
}

func (c *Conveyer) closeChannels() {
	if !c.markClosed() {
		return
	}

	c.sendWG.Wait()

	c.mu.Lock()
	defer c.mu.Unlock()

	for _, channel := range c.channels {
		close(channel)
	}
}
