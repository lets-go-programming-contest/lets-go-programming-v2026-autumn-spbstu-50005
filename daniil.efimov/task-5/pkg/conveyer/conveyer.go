package conveyer

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrChanNotFound = errors.New("chan not found")
	ErrStopped      = errors.New("conveyer is stopped")
)

const Undefined = "undefined"

type DecoratorFunc func(ctx context.Context, input chan string, output chan string) error

type MultiplexerFunc func(ctx context.Context, inputs []chan string, output chan string) error

type SeparatorFunc func(ctx context.Context, input chan string, outputs []chan string) error

type Conveyer struct {
	store   *channelStore
	engine  *engine
	mu      sync.RWMutex
	stopped bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		store:   newChannelStore(size),
		engine:  newEngine(),
		mu:      sync.RWMutex{},
		stopped: false,
	}
}

func (c *Conveyer) RegisterDecorator(fn DecoratorFunc, input, output string) {
	inChannel, outChannel := c.store.get(input), c.store.get(output)

	c.engine.add(func(ctx context.Context) error {
		return fn(ctx, inChannel, outChannel)
	})
}

func (c *Conveyer) RegisterMultiplexer(fn MultiplexerFunc, inputs []string, output string) {
	inChannels, outChannel := c.store.getMany(inputs), c.store.get(output)

	c.engine.add(func(ctx context.Context) error {
		return fn(ctx, inChannels, outChannel)
	})
}

func (c *Conveyer) RegisterSeparator(fn SeparatorFunc, input string, outputs []string) {
	inChannel, outChannels := c.store.get(input), c.store.getMany(outputs)

	c.engine.add(func(ctx context.Context) error {
		return fn(ctx, inChannel, outChannels)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	err := c.engine.start(ctx)

	c.mu.Lock()
	if !c.stopped {
		c.stopped = true
	}
	c.mu.Unlock()

	c.store.closeAll()

	return err
}

func (c *Conveyer) Send(input, data string) error {
	c.mu.RLock()
	if c.stopped {
		c.mu.RUnlock()
		return ErrStopped
	}
	c.mu.RUnlock()

	channel, err := c.store.lookup(input)
	if err != nil {
		return err
	}

	select {
	case <-c.engine.stop:
		return ErrStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	stopped := c.stopped
	c.mu.RUnlock()

	if stopped {
		return "", ErrStopped
	}

	channel, err := c.store.lookup(output)
	if err != nil {
		return "", err
	}

	val, ok := <-channel
	if !ok {
		return Undefined, nil
	}

	return val, nil
}
