package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const undefined = "undefined"

var (
	errChannelNotFound = errors.New("chan not found")
	errAlreadyStarted  = errors.New("conveyer already started")
	errStopped         = errors.New("conveyer stopped")
)

type Conveyer struct {
	mu       sync.Mutex
	started  bool
	size     int
	channels map[string]chan string
	stages   []func(context.Context) error
	stop     chan struct{}
	active   sync.WaitGroup
}

func New(size int) *Conveyer {
	c := new(Conveyer)
	c.size = size
	c.channels = make(map[string]chan string)
	c.stop = make(chan struct{})

	return c
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()

		return errAlreadyStarted
	}

	c.started = true
	c.mu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	failures := make(chan error, 1)

	c.active.Add(len(c.stages))

	for _, stage := range c.stages {
		go func(stage func(context.Context) error) {
			defer c.active.Done()

			if err := stage(runCtx); err != nil {
				select {
				case failures <- err:
					cancel()
				default:
				}
			}
		}(stage)
	}

	<-runCtx.Done()
	c.closeChannels()

	select {
	case err := <-failures:
		return err
	default:
		return nil
	}
}

func (c *Conveyer) closeChannels() {
	c.mu.Lock()
	close(c.stop)
	c.mu.Unlock()

	c.active.Wait()

	for _, channel := range c.channels {
		close(channel)
	}
}

func (c *Conveyer) Send(input, data string) error {
	channel, err := c.beginSend(input)
	if err != nil {
		return err
	}

	defer c.active.Done()

	select {
	case <-c.stop:
		return errStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) beginSend(input string) (chan<- string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	channel, exists := c.channels[input]
	if !exists {
		return nil, fmt.Errorf("%w: %q", errChannelNotFound, input)
	}

	select {
	case <-c.stop:
		return nil, errStopped
	default:
		c.active.Add(1)
	}

	return channel, nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	channel, exists := c.channels[output]
	c.mu.Unlock()

	if !exists {
		return "", fmt.Errorf("%w: %q", errChannelNotFound, output)
	}

	data, open := <-channel
	if !open {
		return undefined, nil
	}

	return data, nil
}
