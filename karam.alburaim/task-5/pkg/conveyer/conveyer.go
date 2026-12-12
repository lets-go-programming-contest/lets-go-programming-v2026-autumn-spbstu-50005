package conveyer

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
)

const undefinedData = "undefined"

var (
	ErrChanNotFound   = errors.New("chan not found")
	ErrAlreadyStarted = errors.New("conveyer already started")
	ErrStopped        = errors.New("conveyer stopped")
)

type worker func(ctx context.Context) error

type Conveyer struct {
	bufferSize int
	mutex      sync.RWMutex
	registry   map[string]chan string
	workers    []worker
	started    atomic.Bool
	stopped    bool
	done       chan struct{}
	stopOnce   sync.Once
}

func New(size int) *Conveyer {
	return &Conveyer{
		bufferSize: size,
		mutex:      sync.RWMutex{},
		registry:   make(map[string]chan string),
		workers:    nil,
		started:    atomic.Bool{},
		stopped:    false,
		done:       make(chan struct{}),
		stopOnce:   sync.Once{},
	}
}

func (c *Conveyer) RegisterDecorator(
	decorator func(ctx context.Context, input chan string, output chan string) error,
	from string,
	to string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	source, target := c.pipe(from), c.pipe(to)

	c.addWorker(func(ctx context.Context) error {
		return decorator(ctx, source, target)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	multiplexer func(ctx context.Context, inputs []chan string, output chan string) error,
	from []string,
	to string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	sources, target := c.pipes(from), c.pipe(to)

	c.addWorker(func(ctx context.Context) error {
		return multiplexer(ctx, sources, target)
	})
}

func (c *Conveyer) RegisterSeparator(
	separator func(ctx context.Context, input chan string, outputs []chan string) error,
	from string,
	to []string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	source, targets := c.pipe(from), c.pipes(to)

	c.addWorker(func(ctx context.Context) error {
		return separator(ctx, source, targets)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	if !c.started.CompareAndSwap(false, true) {
		return ErrAlreadyStarted
	}

	c.mutex.RLock()
	workers := slices.Clone(c.workers)
	c.mutex.RUnlock()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		waitGroup sync.WaitGroup
		errOnce   sync.Once
		runErr    error
	)

	for _, work := range workers {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			err := work(ctx)
			if err != nil {
				errOnce.Do(func() {
					runErr = err

					cancel()
				})
			}
		}()
	}

	waitGroup.Wait()
	c.stop()

	return runErr
}

func (c *Conveyer) Send(input string, data string) error {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	pipe, found := c.registry[input]
	if !found {
		return fmt.Errorf("%w: %q", ErrChanNotFound, input)
	}

	if c.stopped {
		return ErrStopped
	}

	select {
	case pipe <- data:
		return nil
	case <-c.done:
		return ErrStopped
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mutex.RLock()
	pipe, found := c.registry[output]
	c.mutex.RUnlock()

	if !found {
		return "", fmt.Errorf("%w: %q", ErrChanNotFound, output)
	}

	data, open := <-pipe
	if !open {
		return undefinedData, nil
	}

	return data, nil
}

func (c *Conveyer) addWorker(work worker) {
	c.workers = append(c.workers, work)
}

func (c *Conveyer) pipe(name string) chan string {
	if pipe, found := c.registry[name]; found {
		return pipe
	}

	pipe := make(chan string, c.bufferSize)
	c.registry[name] = pipe

	return pipe
}

func (c *Conveyer) pipes(names []string) []chan string {
	result := make([]chan string, 0, len(names))
	for _, name := range names {
		result = append(result, c.pipe(name))
	}

	return result
}

func (c *Conveyer) stop() {
	c.stopOnce.Do(func() {
		close(c.done)

		c.mutex.Lock()
		defer c.mutex.Unlock()

		c.stopped = true

		for _, pipe := range c.registry {
			close(pipe)
		}
	})
}
