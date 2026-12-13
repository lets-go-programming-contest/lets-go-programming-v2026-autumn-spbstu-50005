package conveyer

import (
	"context"
	"errors"
	"sync"
)

const UndefinedValue = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type conveyer interface {
	RegisterDecorator(
		fn func(
			ctx context.Context,
			input chan string,
			output chan string,
		) error,
		input string,
		output string,
	)
	RegisterMultiplexer(
		fn func(
			ctx context.Context,
			inputs []chan string,
			output chan string,
		) error,
		inputs []string,
		output string,
	)
	RegisterSeparator(
		fn func(
			ctx context.Context,
			input chan string,
			outputs []chan string,
		) error,
		input string,
		outputs []string,
	)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type task func(ctx context.Context) error

type Conveyer struct {
	mu       sync.RWMutex
	bufSize  int
	channels map[string]chan string
	tasks    []task
	closer   sync.Once
}

var _ conveyer = (*Conveyer)(nil)

func New(size int) *Conveyer {
	return &Conveyer{
		mu:       sync.RWMutex{},
		bufSize:  max(size, 0),
		channels: make(map[string]chan string),
		tasks:    nil,
		closer:   sync.Once{},
	}
}

func (c *Conveyer) channelFor(id string) chan string {
	channel, ok := c.channels[id]
	if !ok {
		channel = make(chan string, c.bufSize)
		c.channels[id] = channel
	}

	return channel
}
