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
		chanSize: size,
		channels: make(map[string]chan string),
	}
}

func (p *Pipeline) ensureChannelLocked(id string) chan string {
	if ch, exists := p.channels[id]; exists {
		return ch
	}

	ch := make(chan string, p.chanSize)
	p.channels[id] = ch

	return ch
}
