package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefinedValue = "undefined"

var (
	errChanNotFound = errors.New("chan not found")
	errChanClosed   = errors.New("chan is closed")
)

type Conveyer struct {
	mu        sync.RWMutex
	size      int
	channels  map[string]chan string
	handlers  []func(ctx context.Context) error
	sendWg    sync.WaitGroup
	closed    bool
	closeOnce sync.Once
}

func New(size int) *Conveyer {
	return &Conveyer{
		mu:        sync.RWMutex{},
		size:      size,
		channels:  make(map[string]chan string),
		handlers:  nil,
		sendWg:    sync.WaitGroup{},
		closed:    false,
		closeOnce: sync.Once{},
	}
}

func (c *Conveyer) getOrCreateChannel(name string) chan string {
	channel, exists := c.channels[name]
	if !exists {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) RegisterDecorator(
	handlerFunc func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getOrCreateChannel(input)
	outCh := c.getOrCreateChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inChans := make([]chan string, 0, len(inputs))

	for _, name := range inputs {
		inChans = append(inChans, c.getOrCreateChannel(name))
	}

	outCh := c.getOrCreateChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inChans, outCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFunc func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getOrCreateChannel(input)
	outChans := make([]chan string, 0, len(outputs))

	for _, name := range outputs {
		outChans = append(outChans, c.getOrCreateChannel(name))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inCh, outChans)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.RLock()
	handlers := make([]func(ctx context.Context) error, len(c.handlers))
	copy(handlers, c.handlers)
	c.mu.RUnlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var waitGroup sync.WaitGroup

	errCh := make(chan error, 1)
	allDone := make(chan struct{})

	for _, handler := range handlers {
		waitGroup.Add(1)

		go func(handler func(ctx context.Context) error) {
			defer waitGroup.Done()

			if err := handler(runCtx); err != nil {
				select {
				case errCh <- err:
				default:
				}

				cancel()
			}
		}(handler)
	}

	go func() {
		waitGroup.Wait()
		close(allDone)
	}()

	var runErr error

	select {
	case <-ctx.Done():
	case runErr = <-errCh:
	case <-allDone:
	}

	cancel()
	<-allDone
	c.closeChannels()

	return runErr
}

func (c *Conveyer) closeChannels() {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		c.closed = true
		c.mu.Unlock()

		c.sendWg.Wait()

		c.mu.Lock()
		defer c.mu.Unlock()

		for _, ch := range c.channels {
			close(ch)
		}
	})
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	if c.closed {
		c.mu.RUnlock()

		return errChanClosed
	}

	channel, exists := c.channels[input]
	if !exists {
		c.mu.RUnlock()

		return errChanNotFound
	}

	c.sendWg.Add(1)
	c.mu.RUnlock()

	defer c.sendWg.Done()

	channel <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", errChanNotFound
	}

	val, ok := <-channel
	if !ok {
		return undefinedValue, nil
	}

	return val, nil
}
