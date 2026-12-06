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
		handlerFunc func(ctx context.Context, input chan string, output chan string) error,
		input string,
		output string,
	)

	RegisterSeparator(
		handlerFunc func(ctx context.Context, input chan string, outputs []chan string) error,
		input string,
		outputs []string,
	)

	RegisterMultiplexer(
		handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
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
		handlers: make([]func(ctx context.Context) error, 0),
	}
}

func (c *Conveyer) getChannel(name string) (chan string, bool) {
	channel, found := c.channels[name]

	return channel, found
}

func (c *Conveyer) getOrCreate(name string) chan string {
	channel, found := c.channels[name]
	if !found {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) addHandler(handlerFunc func(ctx context.Context) error) {
	c.handlers = append(c.handlers, handlerFunc)
}

func (c *Conveyer) closeAll() {
	for _, channel := range c.channels {
		close(channel)
	}
}

func (c *Conveyer) Send(input string, data string) error {
	channel, found := c.getChannel(input)
	if !found {
		return ErrChannelNotFound
	}

	channel <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, found := c.getChannel(output)
	if !found {
		return "", ErrChannelNotFound
	}

	data, channelOpen := <-channel
	if !channelOpen {
		return undefinedValue, nil
	}

	return data, nil
}

func (c *Conveyer) RegisterDecorator(
	handlerFunc func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inputChannel := c.getOrCreate(input)
	outputChannel := c.getOrCreate(output)

	c.addHandler(func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannel, outputChannel)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFunc func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inputChannel := c.getOrCreate(input)

	outputChannels := make([]chan string, len(outputs))
	for index, name := range outputs {
		outputChannels[index] = c.getOrCreate(name)
	}

	c.addHandler(func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannel, outputChannels)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inputChannels := make([]chan string, len(inputs))
	for index, name := range inputs {
		inputChannels[index] = c.getOrCreate(name)
	}

	outputChannel := c.getOrCreate(output)

	c.addHandler(func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannels, outputChannel)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	runContext, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		waitGroup sync.WaitGroup
		errOnce   sync.Once
		firstErr  error
	)

	waitGroup.Add(len(c.handlers))

	for _, handler := range c.handlers {
		go func(handlerFunc func(ctx context.Context) error) {
			defer waitGroup.Done()

			err := handlerFunc(runContext)
			if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return
			}

			errOnce.Do(func() {
				firstErr = err

				cancel()
			})
		}(handler)
	}

	<-runContext.Done()

	waitGroup.Wait()

	c.closeAll()

	return firstErr
}
