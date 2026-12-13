package conveyer

import (
	"context"
	"errors"
	"sync"
)

type task func(ctx context.Context) error

type engine struct {
	tasks   []task
	stop    chan struct{}
	stopOne sync.Once
}

func newEngine() *engine {
	return &engine{
		tasks: make([]task, 0),
		stop:  make(chan struct{}),
	}
}

func (e *engine) add(t task) {
	e.tasks = append(e.tasks, t)
}

func (e *engine) start(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var wg sync.WaitGroup
	var errOnce sync.Once
	var firstErr error

	for _, t := range e.tasks {
		wg.Add(1)
		go func(fn task) {
			defer wg.Done()
			if err := fn(ctx); err != nil && !errors.Is(err, context.Canceled) {
				errOnce.Do(func() {
					firstErr = err
					cancel()
				})
			}
		}(t)
	}

	<-ctx.Done()
	wg.Wait()

	e.stopOne.Do(func() {
		close(e.stop)
	})

	return firstErr
}
