package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefined = "undefined"

var (
	errChanNotFound = errors.New("chan not found")
	errStopped      = errors.New("conveyer stopped")
	errStarted      = errors.New("conveyer already started")
)

type conveyer interface {
	RegisterDecorator(
		fn func(ctx context.Context, input chan string, output chan string) error,
		input string,
		output string,
	)
	RegisterMultiplexer(
		fn func(ctx context.Context, inputs []chan string, output chan string) error,
		inputs []string,
		output string,
	)
	RegisterSeparator(
		fn func(ctx context.Context, input chan string, outputs []chan string) error,
		input string,
		outputs []string,
	)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

var _ conveyer = (*Pipeline)(nil)

type Pipeline struct {
	size int

	mu       sync.Mutex
	channels map[string]chan string
	handlers []func(context.Context) error
	started  bool

	stopping chan struct{}
	senders  sync.WaitGroup
}

func New(size int) *Pipeline {
	pipeline := new(Pipeline)
	pipeline.size = size
	pipeline.channels = make(map[string]chan string)
	pipeline.stopping = make(chan struct{})

	return pipeline
}

func (p *Pipeline) Run(ctx context.Context) error {
	p.mu.Lock()
	if p.started {
		p.mu.Unlock()

		return errStarted
	}

	p.started = true
	p.mu.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		workers      sync.WaitGroup
		firstFailure sync.Once
		runErr       error
	)

	workers.Add(len(p.handlers))

	for _, handler := range p.handlers {
		go func() {
			defer workers.Done()

			if err := handler(ctx); err != nil && ctx.Err() == nil {
				firstFailure.Do(func() {
					runErr = err

					cancel()
				})
			}
		}()
	}

	<-ctx.Done()

	p.mu.Lock()
	close(p.stopping)
	p.mu.Unlock()

	workers.Wait()
	p.senders.Wait()

	for _, ch := range p.channels {
		close(ch)
	}

	return runErr
}

func (p *Pipeline) Send(input string, data string) error {
	channel, err := p.beginSend(input)
	if err != nil {
		return err
	}
	defer p.senders.Done()

	select {
	case <-p.stopping:
		return errStopped
	case channel <- data:
		return nil
	}
}

func (p *Pipeline) beginSend(input string) (chan<- string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	channel, exists := p.channels[input]
	if !exists {
		return nil, errChanNotFound
	}

	select {
	case <-p.stopping:
		return nil, errStopped
	default:
		p.senders.Add(1)

		return channel, nil
	}
}

func (p *Pipeline) Recv(output string) (string, error) {
	p.mu.Lock()
	channel, exists := p.channels[output]
	p.mu.Unlock()

	if !exists {
		return "", errChanNotFound
	}

	data, open := <-channel
	if !open {
		return undefined, nil
	}

	return data, nil
}
