package conveyer

import (
	"context"
	"errors"
	"sync"
)

const UndefinedValue = "undefined"

var (
	ErrChanNotFound   = errors.New("chan not found")
	ErrConveyerClosed = errors.New("conveyer is closed")
)

type Conveyer struct {
	size     int
	mu       sync.RWMutex
	channels map[string]chan string
	handlers []func(ctx context.Context) error
	closed   bool
	stopCh   chan struct{}
	stopOnce sync.Once
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:     size,
		mu:       sync.RWMutex{},
		channels: make(map[string]chan string),
		handlers: make([]func(ctx context.Context) error, 0),
		closed:   false,
		stopCh:   make(chan struct{}),
		stopOnce: sync.Once{},
	}
}

func (c *Conveyer) getChan(name string) chan string {
	channel, exists := c.channels[name]
	if !exists {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) getChans(names []string) []chan string {
	res := make([]chan string, len(names))
	for i, name := range names {
		res[i] = c.getChan(name)
	}

	return res
}

func (c *Conveyer) RegisterDecorator(
	handlerFunc func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getChan(input)
	outCh := c.getChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inCh, outCh)
	})

	return nil
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	inChs := c.getChans(inputs)
	outCh := c.getChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inChs, outCh)
	})

	return nil
}

func (c *Conveyer) RegisterSeparator(
	handlerFunc func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getChan(input)
	outChs := c.getChans(outputs)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inCh, outChs)
	})

	return nil
}

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mu.RLock()
	fns := append([]func(ctx context.Context) error(nil), c.handlers...)
	c.mu.RUnlock()

	var (
		waitGroup sync.WaitGroup
		errOnce   sync.Once
		firstErr  error
	)

	errCh := make(chan error, len(fns))

	for _, handler := range fns {
		waitGroup.Add(1)

		go func(runner func(ctx context.Context) error) {
			defer waitGroup.Done()

			err := runner(runCtx)
			if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return
			}

			errOnce.Do(func() {
				firstErr = err
				errCh <- err

				cancel()
			})
		}(handler)
	}

	<-runCtx.Done()
	waitGroup.Wait()
	close(errCh)

	c.stopOnce.Do(func() {
		close(c.stopCh)
	})

	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.closed {
		c.closed = true

		for _, channel := range c.channels {
			close(channel)
		}
	}

	return firstErr
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	if c.closed {
		c.mu.RUnlock()

		return ErrConveyerClosed
	}

	channel, exists := c.channels[input]
	c.mu.RUnlock()

	if !exists {
		return ErrChanNotFound
	}

	select {
	case channel <- data:
		return nil
	case <-c.stopCh:
		return ErrConveyerClosed
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", ErrChanNotFound
	}

	val, ok := <-channel
	if !ok {
		return UndefinedValue, nil
	}

	return val, nil
}
