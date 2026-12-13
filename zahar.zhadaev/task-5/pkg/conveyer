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
		channels: make(map[string]chan string),
		handlers: make([]func(ctx context.Context) error, 0),
		stopCh:   make(chan struct{}),
	}
}

func (c *Conveyer) getChan(name string) chan string {
	ch, exists := c.channels[name]
	if !exists {
		ch = make(chan string, c.size)
		c.channels[name] = ch
	}

	return ch
}

func (c *Conveyer) getChans(names []string) []chan string {
	res := make([]chan string, len(names))
	for i, name := range names {
		res[i] = c.getChan(name)
	}

	return res
}

func (c *Conveyer) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getChan(input)
	outCh := c.getChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inCh, outCh)
	})

	return nil
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	inChs := c.getChans(inputs)
	outCh := c.getChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inChs, outCh)
	})

	return nil
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getChan(input)
	outChs := c.getChans(outputs)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inCh, outChs)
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
		wg       sync.WaitGroup
		errOnce  sync.Once
		firstErr error
	)

	for _, h := range fns {
		wg.Add(1)

		go func(runner func(ctx context.Context) error) {
			defer wg.Done()

			err := runner(runCtx)
			if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return
			}

			errOnce.Do(func() {
				firstErr = err
				cancel()
			})
		}(h)
	}

	<-runCtx.Done()
	wg.Wait()

	c.stopOnce.Do(func() {
		close(c.stopCh)
	})

	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.closed {
		c.closed = true
		for _, ch := range c.channels {
			close(ch)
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

	ch, exists := c.channels[input]
	c.mu.RUnlock()

	if !exists {
		return ErrChanNotFound
	}

	select {
	case ch <- data:
		return nil
	case <-c.stopCh:
		return ErrConveyerClosed
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	ch, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", ErrChanNotFound
	}

	val, ok := <-ch
	if !ok {
		return UndefinedValue, nil
	}

	return val, nil
}
