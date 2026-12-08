package conveyer

import (
	"context"
	"errors"
	"sync"
)

func (p *Pipeline) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer p.closeAllChannels()

	p.mu.RLock()
	workers := make([]workerFunc, len(p.workers))
	copy(workers, p.workers)
	p.mu.RUnlock()

	if len(workers) == 0 {
		<-runCtx.Done()
		return nil
	}

	var (
		wg       sync.WaitGroup
		errOnce  sync.Once
		firstErr error
	)

	for _, worker := range workers {
		wg.Add(1)

		go func(fn workerFunc) {
			defer wg.Done()

			if err := fn(runCtx); err != nil {
				errOnce.Do(func() {
					firstErr = err
					cancel()
				})
			}
		}(worker)
	}

	wg.Wait()

	if firstErr != nil && !isParentCancel(ctx, firstErr) {
		return firstErr
	}

	return nil
}

func (p *Pipeline) Send(input string, data string) error {
	p.mu.RLock()
	ch, exists := p.channels[input]
	p.mu.RUnlock()

	if !exists {
		return ErrChanNotFound
	}

	ch <- data

	return nil
}

func (p *Pipeline) Recv(output string) (string, error) {
	p.mu.RLock()
	ch, exists := p.channels[output]
	p.mu.RUnlock()

	if !exists {
		return "", ErrChanNotFound
	}

	val, ok := <-ch
	if !ok {
		return UndefinedValue, nil
	}

	return val, nil
}

func (p *Pipeline) closeAllChannels() {
	p.closeOnce.Do(func() {
		p.mu.Lock()
		defer p.mu.Unlock()

		for _, ch := range p.channels {
			close(ch)
		}
	})
}

func isParentCancel(parentCtx context.Context, err error) bool {
	return parentCtx.Err() != nil && errors.Is(err, parentCtx.Err())
}
