package conveyer

import (
	"context"
	"errors"
	"sync"
)

const UndefinedValue = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type Conveyer struct {
	size      int
	channels  map[string]chan string
	handlers  []func(ctx context.Context) error
	mu        sync.RWMutex
	closeOnce sync.Once
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:      size,
		channels:  make(map[string]chan string),
		handlers:  make([]func(ctx context.Context) error, 0),
		mu:        sync.RWMutex{},
		closeOnce: sync.Once{},
	}
}

func (c *Conveyer) getOrCreateChan(name string) chan string {
	targetCh, exists := c.channels[name]
	if !exists {
		targetCh = make(chan string, c.size)
		c.channels[name] = targetCh
	}

	return targetCh
}

func (c *Conveyer) RegisterDecorator(
	handlerFn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getOrCreateChan(input)
	outCh := c.getOrCreateChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFn(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inChans := make([]chan string, 0, len(inputs))
	for _, inName := range inputs {
		inChans = append(inChans, c.getOrCreateChan(inName))
	}

	outCh := c.getOrCreateChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFn(ctx, inChans, outCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getOrCreateChan(input)
	outChans := make([]chan string, 0, len(outputs))

	for _, outName := range outputs {
		outChans = append(outChans, c.getOrCreateChan(outName))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFn(ctx, inCh, outChans)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.RLock()
	handlers := make([]func(ctx context.Context) error, len(c.handlers))
	copy(handlers, c.handlers)
	c.mu.RUnlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var waitGroup sync.WaitGroup

	errCh := make(chan error, 1)

	for _, handler := range handlers {
		waitGroup.Add(1)

		go func(fn func(context.Context) error) {
			defer waitGroup.Done()

			if err := fn(runCtx); err != nil {
				select {
				case errCh <- err:
					cancel()
				default:
				}
			}
		}(handler)
	}

	done := make(chan struct{})

	go func() {
		waitGroup.Wait()
		close(done)
	}()

	var runErr error

	select {
	case <-ctx.Done():
	case err := <-errCh:
		runErr = err
	case <-done:
	}

	cancel()
	waitGroup.Wait()
	c.closeAllChannels()

	return runErr
}

func (c *Conveyer) closeAllChannels() {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		defer c.mu.Unlock()

		for _, targetCh := range c.channels {
			close(targetCh)
		}
	})
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	targetCh, exists := c.channels[input]
	c.mu.RUnlock()

	if !exists {
		return ErrChanNotFound
	}

	targetCh <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	targetCh, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", ErrChanNotFound
	}

	val, ok := <-targetCh
	if !ok {
		return UndefinedValue, nil
	}

	return val, nil
}
