package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const Undefined = "undefined"

var (
	ErrChanNotFound = errors.New("chan not found")
	ErrStopped      = errors.New("conveyer stopped")
	ErrAlreadyRun   = errors.New("conveyer already started")
)

type conveyer interface {
	RegisterDecorator(handlerFunc func(context.Context, chan string, chan string) error, input string, output string)
	RegisterMultiplexer(
		handlerFunc func(context.Context, []chan string, chan string) error,
		inputs []string,
		output string,
	)
	RegisterSeparator(handlerFunc func(context.Context, chan string, []chan string) error, input string, outputs []string)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

var _ conveyer = (*Conveyer)(nil)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	started  bool
	done     chan struct{}
	mu       sync.RWMutex
	sendMu   sync.RWMutex
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		handlers: nil,
		started:  false,
		done:     make(chan struct{}),
		mu:       sync.RWMutex{},
		sendMu:   sync.RWMutex{},
	}
}

// getOrCreate must be called with mu locked.
func (c *Conveyer) getOrCreate(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) channelList(names []string) []chan string {
	channels := make([]chan string, len(names))

	for i, name := range names {
		channels[i] = c.getOrCreate(name)
	}

	return channels
}

func (c *Conveyer) checkRegistration() {
	if c.started {
		panic(ErrAlreadyRun)
	}
}

func (c *Conveyer) RegisterDecorator(
	handlerFunc func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.checkRegistration()

	in := c.getOrCreate(input)
	out := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunc func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.checkRegistration()

	in := c.channelList(inputs)
	out := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFunc func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.checkRegistration()

	in := c.getOrCreate(input)
	out := c.channelList(outputs)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, in, out)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.started {
		c.mu.Unlock()

		return ErrAlreadyRun
	}

	c.started = true

	c.mu.Unlock()

	workerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		waitGroup    sync.WaitGroup
		firstFailure sync.Once
		runErr       error
	)

	waitGroup.Add(len(c.handlers))

	for _, handler := range c.handlers {
		go func(handlerFunc func(context.Context) error) {
			defer waitGroup.Done()

			err := handlerFunc(workerCtx)
			if err == nil || (workerCtx.Err() != nil && errors.Is(err, workerCtx.Err())) {
				return
			}

			firstFailure.Do(func() {
				runErr = err

				cancel()
			})
		}(handler)
	}

	<-workerCtx.Done()
	close(c.done)
	waitGroup.Wait()
	c.closeChannels()

	return runErr
}

func (c *Conveyer) closeChannels() {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	for _, channel := range c.channels {
		close(channel)
	}
}

func (c *Conveyer) findChannel(name string) (chan string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, ok := c.channels[name]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrChanNotFound, name)
	}

	return channel, nil
}

func (c *Conveyer) Send(input string, data string) error {
	channel, err := c.findChannel(input)
	if err != nil {
		return err
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	select {
	case <-c.done:
		return ErrStopped
	default:
	}

	select {
	case <-c.done:
		return ErrStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, err := c.findChannel(output)
	if err != nil {
		return "", err
	}

	data, ok := <-channel
	if !ok {
		return Undefined, nil
	}

	return data, nil
}
