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
		size:     size,
		channels: make(map[string]chan string),
	}
}

func (c *Conveyer) getOrCreateChannel(name string) chan string {
	ch, exists := c.channels[name]
	if !exists {
		ch = make(chan string, c.size)
		c.channels[name] = ch
	}

	return ch
}

func (c *Conveyer) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getOrCreateChannel(input)
	outCh := c.getOrCreateChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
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
		return fn(ctx, inChans, outCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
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
		return fn(ctx, inCh, outChans)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.RLock()
	handlers := make([]func(ctx context.Context) error, len(c.handlers))
	copy(handlers, c.handlers)
	c.mu.RUnlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var wg sync.WaitGroup
	errCh := make(chan error, 1)
	allDone := make(chan struct{})

	for _, h := range handlers {
		wg.Add(1)

		go func(handler func(ctx context.Context) error) {
			defer wg.Done()

			if err := handler(runCtx); err != nil {
				select {
				case errCh <- err:
				default:
				}

				cancel()
			}
		}(h)
	}

	go func() {
		wg.Wait()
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

	ch, exists := c.channels[input]
	if !exists {
		c.mu.RUnlock()

		return errChanNotFound
	}

	c.sendWg.Add(1)
	c.mu.RUnlock()

	defer c.sendWg.Done()

	ch <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	ch, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", errChanNotFound
	}

	val, ok := <-ch
	if !ok {
		return undefinedValue, nil
	}

	return val, nil
}
