package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	errChannelNotFound = errors.New("chan not found")
	errChannelClosed   = errors.New("chan is closed")
	errStopped         = errors.New("conveyer is stopped")
	errAlreadyStarted  = errors.New("conveyer has already been started")
)

type stream struct {
	data    chan string
	closed  chan struct{}
	mu      sync.RWMutex
	once    sync.Once
	writers int
}

func (s *stream) close() {
	s.once.Do(func() {
		close(s.closed)
		s.mu.Lock()
		defer s.mu.Unlock()

		close(s.data)
	})
}

func (s *stream) send(data string, stopped <-chan struct{}) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	select {
	case <-stopped:
		return errStopped
	case <-s.closed:
		return errChannelClosed
	default:
	}

	select {
	case <-stopped:
		return errStopped
	case <-s.closed:
		return errChannelClosed
	case s.data <- data:
		return nil
	}
}

type worker struct {
	run     func(context.Context) error
	outputs []*stream
}

type Conveyer struct {
	mu       sync.RWMutex
	channels map[string]*stream
	workers  []worker
	stopped  chan struct{}
	size     int
	started  bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		mu:       sync.RWMutex{},
		channels: make(map[string]*stream),
		workers:  nil,
		stopped:  make(chan struct{}),
		size:     max(size, 0),
		started:  false,
	}
}

func (c *Conveyer) RegisterDecorator(
	handlerFunc func(context.Context, chan string, chan string) error,
	input, output string,
) {
	c.register([]string{input}, []string{output},
		func(ctx context.Context, inputs, outputs []chan string) error {
			return handlerFunc(ctx, inputs[0], outputs[0])
		})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunc func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.register(inputs, []string{output},
		func(ctx context.Context, inputs, outputs []chan string) error {
			return handlerFunc(ctx, inputs, outputs[0])
		})
}

func (c *Conveyer) RegisterSeparator(
	handlerFunc func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.register([]string{input}, outputs,
		func(ctx context.Context, inputs, outputs []chan string) error {
			return handlerFunc(ctx, inputs[0], outputs)
		})
}

func (c *Conveyer) register(
	inputs, outputs []string,
	handlerFunc func(context.Context, []chan string, []chan string) error,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		panic(errAlreadyStarted)
	}

	inputChannels := c.getChannels(inputs)
	outputChannels := c.getChannels(outputs)
	outputStreams := make([]*stream, len(outputs))

	for index, name := range outputs {
		outputStreams[index] = c.channels[name]
		outputStreams[index].writers++
	}

	c.workers = append(c.workers, worker{
		run: func(ctx context.Context) error {
			return handlerFunc(ctx, inputChannels, outputChannels)
		},
		outputs: outputStreams,
	})
}

func (c *Conveyer) getChannels(names []string) []chan string {
	channels := make([]chan string, len(names))

	for index, name := range names {
		channel, found := c.channels[name]
		if !found {
			channel = &stream{
				data:    make(chan string, c.size),
				closed:  make(chan struct{}),
				mu:      sync.RWMutex{},
				once:    sync.Once{},
				writers: 0,
			}
			c.channels[name] = channel
		}

		channels[index] = channel.data
	}

	return channels
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()

		return errAlreadyStarted
	}

	c.started = true
	c.mu.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make(chan error, len(c.workers))

	var group sync.WaitGroup

	for _, handler := range c.workers {
		group.Add(1)

		go func(handler worker) {
			defer group.Done()

			err := handler.run(ctx)
			c.finish(handler.outputs)
			results <- err
		}(handler)
	}

	err := wait(ctx, results, len(c.workers))

	cancel()
	close(c.stopped)
	group.Wait()

	for _, channel := range c.channels {
		channel.close()
	}

	return err
}

func wait(ctx context.Context, results <-chan error, count int) error {
	for range count {
		select {
		case <-ctx.Done():
			return nil
		case err := <-results:
			if err != nil {
				return fmt.Errorf("handler failed: %w", err)
			}
		}
	}

	return nil
}

func (c *Conveyer) finish(outputs []*stream) {
	for _, output := range outputs {
		c.mu.Lock()
		output.writers--
		lastWriter := output.writers == 0
		c.mu.Unlock()

		if lastWriter {
			output.close()
		}
	}
}

func (c *Conveyer) lookup(name string) (*stream, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, found := c.channels[name]
	if !found {
		return nil, fmt.Errorf("%w: %s", errChannelNotFound, name)
	}

	return channel, nil
}

func (c *Conveyer) Send(input, data string) error {
	channel, err := c.lookup(input)
	if err != nil {
		return err
	}

	return channel.send(data, c.stopped)
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, err := c.lookup(output)
	if err != nil {
		return "", err
	}

	data, open := <-channel.data
	if !open {
		return "undefined", nil
	}

	return data, nil
}
