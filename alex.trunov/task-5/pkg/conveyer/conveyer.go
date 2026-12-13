package conveyer
 
import (
	"context"
	"errors"
	"sync"
)
 
const undefinedValue = "undefined"
 
var (
	ErrChanNotFound = errors.New("chan not found")
	ErrStopped      = errors.New("conveyer is stopped")
)
 
type handler func(ctx context.Context) error
 
type Conveyer struct {
	size int
 
	mutex    sync.RWMutex
	chans    map[string]chan string
	handlers []handler
	closed   bool
 
	stopOnce sync.Once
	done     chan struct{}
}
 
func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		mutex:    sync.RWMutex{},
		chans:    make(map[string]chan string),
		handlers: nil,
		closed:   false,
		stopOnce: sync.Once{},
		done:     make(chan struct{}),
	}
}
 
func (c *Conveyer) channelLocked(identifier string) chan string {
	channel, found := c.chans[identifier]
 
	if !found {
		channel = make(chan string, c.size)
		c.chans[identifier] = channel
	}
 
	return channel
}
 
func (c *Conveyer) RegisterDecorator(
	process func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
 
	inputChan := c.channelLocked(input)
	outputChan := c.channelLocked(output)
 
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return process(ctx, inputChan, outputChan)
	})
}
 
func (c *Conveyer) RegisterMultiplexer(
	process func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
 
	inputChans := make([]chan string, 0, len(inputs))
	for _, identifier := range inputs {
		inputChans = append(inputChans, c.channelLocked(identifier))
	}
 
	outputChan := c.channelLocked(output)
 
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return process(ctx, inputChans, outputChan)
	})
}
 
func (c *Conveyer) RegisterSeparator(
	process func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
 
	inputChan := c.channelLocked(input)
 
	outputChans := make([]chan string, 0, len(outputs))
	for _, identifier := range outputs {
		outputChans = append(outputChans, c.channelLocked(identifier))
	}
 
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return process(ctx, inputChan, outputChans)
	})
}
 
func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
 
	c.mutex.RLock()
	handlers := append([]handler(nil), c.handlers...)
	c.mutex.RUnlock()
 
	errs := make(chan error, len(handlers))
 
	var waitGroup sync.WaitGroup
 
	for _, current := range handlers {
		waitGroup.Add(1)
 
		go runHandler(ctx, &waitGroup, current, errs)
	}
 
	var runErr error
 
	select {
	case <-ctx.Done():
	case runErr = <-errs:
	}
 
	cancel()
	waitGroup.Wait()
	c.stop()
 
	return runErr
}
 
func runHandler(ctx context.Context, waitGroup *sync.WaitGroup, current handler, errs chan<- error) {
	defer waitGroup.Done()
 
	if err := current(ctx); err != nil {
		errs <- err
	}
}
 
func (c *Conveyer) stop() {
	c.stopOnce.Do(func() {
		close(c.done)
	})
 
	c.mutex.Lock()
	defer c.mutex.Unlock()
 
	if c.closed {
		return
	}
 
	c.closed = true
 
	for _, channel := range c.chans {
		close(channel)
	}
}
 
func (c *Conveyer) Send(input string, data string) error {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
 
	channel, found := c.chans[input]
 
	if !found {
		return ErrChanNotFound
	}
 
	if c.closed {
		return ErrStopped
	}
 
	select {
	case channel <- data:
		return nil
	case <-c.done:
		return ErrStopped
	}
}
 
func (c *Conveyer) Recv(output string) (string, error) {
	c.mutex.RLock()
	channel, found := c.chans[output]
	c.mutex.RUnlock()
 
	if !found {
		return "", ErrChanNotFound
	}
 
	value, open := <-channel
 
	if !open {
		return undefinedValue, nil
	}
 
	return value, nil
}
 