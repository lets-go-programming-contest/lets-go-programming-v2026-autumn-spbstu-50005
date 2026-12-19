package conveyer

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
)

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	defer c.closeAll()

	c.mu.RLock()
	tasks := slices.Clone(c.tasks)
	c.mu.RUnlock()

	if len(tasks) == 0 {
		<-runCtx.Done()

		return nil
	}

	var (
		waitGroup sync.WaitGroup
		failOnce  sync.Once
		firstErr  error
	)

	for _, current := range tasks {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			err := current(runCtx)
			if err == nil || isCancel(ctx, err) {
				return
			}

			failOnce.Do(func() {
				firstErr = err

				cancel()
			})
		}()
	}

	waitGroup.Wait()

	if firstErr != nil {
		return fmt.Errorf("conveyer run: %w", firstErr)
	}

	return nil
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	channel, ok := c.channels[input]
	c.mu.RUnlock()

	if !ok {
		return ErrChanNotFound
	}

	channel <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, ok := c.channels[output]
	c.mu.RUnlock()

	if !ok {
		return "", ErrChanNotFound
	}

	value, open := <-channel
	if !open {
		return UndefinedValue, nil
	}

	return value, nil
}

func (c *Conveyer) closeAll() {
	c.closer.Do(func() {
		c.mu.Lock()
		defer c.mu.Unlock()

		for _, channel := range c.channels {
			close(channel)
		}
	})
}

func isCancel(parent context.Context, err error) bool {
	return parent.Err() != nil && errors.Is(err, parent.Err())
}
