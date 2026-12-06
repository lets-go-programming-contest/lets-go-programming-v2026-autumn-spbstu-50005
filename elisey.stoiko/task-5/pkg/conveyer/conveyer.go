package conveyer

import (
	"context"
	"errors"
	"sync"
)

var ErrChannelNotFound = errors.New("chan not found")

const undefinedValue = "undefined"

type conveyer interface {
	RegisterDecorator(
		fn func(ctx context.Context, input chan string, output chan string) error,
		input string,
		output string,
	)

	RegisterSeparator(
		fn func(ctx context.Context, input chan string, outputs []chan string) error,
		input string,
		outputs []string,
	)

	RegisterMultiplexer(
		fn func(ctx context.Context, inputs []chan string, output chan string) error,
		inputs []string,
		output string,
	)

	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

var _ conveyer = (*Conveyer)(nil)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(ctx context.Context) error
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
	}
}

func (c *Conveyer) getChannel(name string) (chan string, bool) {
	ch, ok := c.channels[name]
	return ch, ok
}

func (c *Conveyer) getOrCreate(name string) chan string {
	ch, ok := c.channels[name]
	if !ok {
		ch = make(chan string, c.size)
		c.channels[name] = ch
	}

	return ch
}

func (c *Conveyer) addHandler(h func(ctx context.Context) error) {
	c.handlers = append(c.handlers, h)
}

func (c *Conveyer) closeAll() {
	for _, ch := range c.channels {
		close(ch)
	}
}

func (c *Conveyer) Send(input string, data string) error {
	ch, ok := c.getChannel(input)
	if !ok {
		return ErrChannelNotFound
	}

	ch <- data
	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch, ok := c.getChannel(output)
	if !ok {
		return "", ErrChannelNotFound
	}

	data, ok := <-ch
	if !ok {
		return undefinedValue, nil
	}

	return data, nil
}

func (c *Conveyer) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	in := c.getOrCreate(input)
	out := c.getOrCreate(output)

	c.addHandler(func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	in := c.getOrCreate(input)

	outs := make([]chan string, len(outputs))
	for i, name := range outputs {
		outs[i] = c.getOrCreate(name)
	}

	c.addHandler(func(ctx context.Context) error {
		return fn(ctx, in, outs)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	ins := make([]chan string, len(inputs))
	for i, name := range inputs {
		ins[i] = c.getOrCreate(name)
	}
	out := c.getOrCreate(output)

	c.addHandler(func(ctx context.Context) error {
		return fn(ctx, ins, out)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		wg       sync.WaitGroup
		errOnce  sync.Once
		firstErr error
	)

	wg.Add(len(c.handlers))
	for _, h := range c.handlers {
		go func(h func(ctx context.Context) error) {
			defer wg.Done()

			err := h(ctx)
			if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return
			}

			errOnce.Do(func() {
				firstErr = err
				cancel()
			})
		}(h)
	}

	<-ctx.Done()

	wg.Wait()

	c.closeAll()

	return firstErr
}
