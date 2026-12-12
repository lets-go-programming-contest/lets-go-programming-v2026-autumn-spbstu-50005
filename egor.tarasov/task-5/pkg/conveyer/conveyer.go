package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefined = "undefined"

var (
	ErrChanNotFound   = errors.New("chan not found")
	ErrConveyerClosed = errors.New("conveyer is stopped")
)

type (
	decoratorFunc   = func(ctx context.Context, input chan string, output chan string) error
	multiplexerFunc = func(ctx context.Context, inputs []chan string, output chan string) error
	separatorFunc   = func(ctx context.Context, input chan string, outputs []chan string) error
)

type conveyer interface {
	RegisterDecorator(fn decoratorFunc, input string, output string)
	RegisterMultiplexer(fn multiplexerFunc, inputs []string, output string)
	RegisterSeparator(fn separatorFunc, input string, outputs []string)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

var _ conveyer = (*Conveyer)(nil)

type Conveyer struct {
	size     int
	mutex    sync.RWMutex
	channels map[string]chan string
	handlers []func(ctx context.Context) error
	closed   bool
	stopped  chan struct{}
	stopOnce sync.Once
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		mutex:    sync.RWMutex{},
		channels: make(map[string]chan string),
		handlers: nil,
		closed:   false,
		stopped:  make(chan struct{}),
		stopOnce: sync.Once{},
	}
}

func (c *Conveyer) channel(name string) chan string {
	ch, exists := c.channels[name]
	if !exists {
		ch = make(chan string, c.size)
		c.channels[name] = ch
	}

	return ch
}

func (c *Conveyer) channelList(names []string) []chan string {
	list := make([]chan string, len(names))
	for i, name := range names {
		list[i] = c.channel(name)
	}

	return list
}

func (c *Conveyer) RegisterDecorator(fn decoratorFunc, input string, output string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	in, out := c.channel(input), c.channel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(fn multiplexerFunc, inputs []string, output string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	ins, out := c.channelList(inputs), c.channel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, ins, out)
	})
}

func (c *Conveyer) RegisterSeparator(fn separatorFunc, input string, outputs []string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	in, outs := c.channel(input), c.channelList(outputs)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, outs)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mutex.RLock()
	handlers := append([]func(ctx context.Context) error(nil), c.handlers...)
	c.mutex.RUnlock()

	var (
		waitGroup sync.WaitGroup
		errOnce   sync.Once
		firstErr  error
	)

	for _, handler := range handlers {
		waitGroup.Add(1)

		go func(run func(ctx context.Context) error) {
			defer waitGroup.Done()

			err := run(runCtx)
			if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return
			}

			errOnce.Do(func() {
				firstErr = err

				cancel()
			})
		}(handler)
	}

	<-runCtx.Done()
	waitGroup.Wait()

	c.stopOnce.Do(func() {
		close(c.stopped)
	})

	c.mutex.Lock()
	defer c.mutex.Unlock()

	if !c.closed {
		c.closed = true

		for _, ch := range c.channels {
			close(ch)
		}
	}

	return firstErr
}

func (c *Conveyer) Send(input string, data string) error {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	if c.closed {
		return ErrConveyerClosed
	}

	ch, exists := c.channels[input]
	if !exists {
		return ErrChanNotFound
	}

	select {
	case ch <- data:
		return nil
	case <-c.stopped:
		return ErrConveyerClosed
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mutex.RLock()
	ch, exists := c.channels[output]
	c.mutex.RUnlock()

	if !exists {
		return "", ErrChanNotFound
	}

	data, open := <-ch
	if !open {
		return undefined, nil
	}

	return data, nil
}
