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

type Conveyer struct {
	size     int
	mutex    sync.RWMutex
	channels map[string]chan string
	handlers []func(ctx context.Context) error
	done     chan struct{}
	closed   bool
	sendWG   sync.WaitGroup
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		mutex:    sync.RWMutex{},
		channels: make(map[string]chan string),
		handlers: make([]func(ctx context.Context) error, 0),
		done:     make(chan struct{}),
		closed:   false,
		sendWG:   sync.WaitGroup{},
	}
}

func (c *Conveyer) getOrCreate(name string) chan string {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) find(name string) (chan string, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	channel, ok := c.channels[name]

	return channel, ok
}

func (c *Conveyer) RegisterDecorator(
	decorator func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inputChan := c.getOrCreate(input)
	outputChan := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return decorator(ctx, inputChan, outputChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	multiplexer func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inputChans := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inputChans = append(inputChans, c.getOrCreate(name))
	}

	outputChan := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return multiplexer(ctx, inputChans, outputChan)
	})
}

func (c *Conveyer) RegisterSeparator(
	separator func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inputChan := c.getOrCreate(input)

	outputChans := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outputChans = append(outputChans, c.getOrCreate(name))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return separator(ctx, inputChan, outputChans)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(c.handlers))
	done := make(chan struct{})

	var waitGroup sync.WaitGroup

	for _, handler := range c.handlers {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			if err := handler(ctx); err != nil {
				errCh <- fmt.Errorf("handler failed: %w", err)
			}
		}()
	}

	go func() {
		waitGroup.Wait()
		close(done)
	}()

	var result error

	select {
	case <-ctx.Done():
	case result = <-errCh:
	case <-done:
	}

	cancel()
	waitGroup.Wait()
	c.closeAll()

	return result
}

func (c *Conveyer) markClosed() bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.closed {
		return false
	}

	c.closed = true
	close(c.done)

	return true
}

func (c *Conveyer) closeAll() {
	if !c.markClosed() {
		return
	}

	c.sendWG.Wait()

	c.mutex.Lock()
	defer c.mutex.Unlock()

	for _, channel := range c.channels {
		close(channel)
	}
}

func (c *Conveyer) acquireSend(name string) (chan string, error) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	if c.closed {
		return nil, ErrConveyerClosed
	}

	channel, ok := c.channels[name]
	if !ok {
		return nil, ErrChanNotFound
	}

	c.sendWG.Add(1)

	return channel, nil
}

func (c *Conveyer) Send(input string, data string) error {
	channel, err := c.acquireSend(input)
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
	channel, exists := c.find(output)
	if !exists {
		return "", ErrChanNotFound
	}

	data, opened := <-channel
	if !opened {
		return undefined, nil
	}

	return data, nil
}
