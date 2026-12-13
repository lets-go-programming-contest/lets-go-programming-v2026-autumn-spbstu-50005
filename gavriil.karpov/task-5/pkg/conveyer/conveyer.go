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
		channels: make(map[string]chan string),
		done:     make(chan struct{}),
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
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	in := c.getOrCreate(input)
	out := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	ins := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		ins = append(ins, c.getOrCreate(name))
	}

	out := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, ins, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	in := c.getOrCreate(input)

	outs := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outs = append(outs, c.getOrCreate(name))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, outs)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(c.handlers))
	done := make(chan struct{})

	var wg sync.WaitGroup

	for _, handler := range c.handlers {
		wg.Add(1)

		go func() {
			defer wg.Done()

			if err := handler(ctx); err != nil {
				errCh <- fmt.Errorf("handler failed: %w", err)
			}
		}()
	}

	go func() {
		wg.Wait()
		close(done)
	}()

	var result error

	select {
	case <-ctx.Done():
	case result = <-errCh:
	case <-done:
	}

	cancel()
	wg.Wait()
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
	channel, ok := c.find(output)
	if !ok {
		return "", ErrChanNotFound
	}

	data, ok := <-channel
	if !ok {
		return undefined, nil
	}

	return data, nil
}
