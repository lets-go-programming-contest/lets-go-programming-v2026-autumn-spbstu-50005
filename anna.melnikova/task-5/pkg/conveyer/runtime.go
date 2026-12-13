package conveyer

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/sync/errgroup"
)

func (p *Pipeline) Run(ctx context.Context) error {
	group, runCtx := errgroup.WithContext(ctx)

	defer p.closeAllChannels()

	p.mu.RLock()
	workers := make([]workerFunc, len(p.workers))
	copy(workers, p.workers)
	p.mu.RUnlock()

	if len(workers) == 0 {
		<-runCtx.Done()

		return nil
	}

	for _, worker := range workers {
		currentWorker := worker

		group.Go(func() error {
			return currentWorker(runCtx)
		})
	}

	if err := group.Wait(); err != nil && !isParentCancel(ctx, err) {
		return fmt.Errorf("pipeline run: %w", err)
	}

	return nil
}

func (p *Pipeline) Send(input string, data string) error {
	p.mu.RLock()
	channel, exists := p.channels[input]
	p.mu.RUnlock()

	if !exists {
		return ErrChanNotFound
	}

	channel <- data

	return nil
}

func (p *Pipeline) Recv(output string) (string, error) {
	p.mu.RLock()
	channel, exists := p.channels[output]
	p.mu.RUnlock()

	if !exists {
		return "", ErrChanNotFound
	}

	val, ok := <-channel
	if !ok {
		return UndefinedValue, nil
	}

	return val, nil
}

func (p *Pipeline) closeAllChannels() {
	p.closeOnce.Do(func() {
		p.mu.Lock()
		defer p.mu.Unlock()

		for _, channel := range p.channels {
			close(channel)
		}
	})
}

func isParentCancel(parentCtx context.Context, err error) bool {
	return parentCtx.Err() != nil && errors.Is(err, parentCtx.Err())
}
