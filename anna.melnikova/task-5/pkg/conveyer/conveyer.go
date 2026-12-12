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

type workerFunc func(ctx context.Context) error

type Pipeline struct {
	mu        sync.RWMutex
	chanSize  int
	channels  map[string]chan string
	workers   []workerFunc
	closeOnce sync.Once
}

var _ conveyer = (*Pipeline)(nil)

func New(size int) *Pipeline {
	if size < 0 {
		size = 0
	}

	return &Pipeline{
		mu:        sync.RWMutex{},
		chanSize:  size,
		channels:  make(map[string]chan string),
		workers:   nil,
		closeOnce: sync.Once{},
	}
}

func (p *Pipeline) ensureChannelLocked(chanID string) chan string {
	if channel, exists := p.channels[chanID]; exists {
		return channel
	}

	channel := make(chan string, p.chanSize)
	p.channels[chanID] = channel

	return channel
}
