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
		tasks:   make([]task, 0),
		stop:    make(chan struct{}),
		stopOne: sync.Once{},
	}
}

func (e *engine) add(t task) {
	e.tasks = append(e.tasks, t)
}

func (e *engine) start(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		waitGroup sync.WaitGroup
		errOnce   sync.Once
		firstErr  error
	)

	for _, handler := range e.tasks {
		waitGroup.Add(1)

		go func(fn task) {
			defer waitGroup.Done()

			if err := fn(ctx); err != nil && !errors.Is(err, context.Canceled) {
				errOnce.Do(func() {
					firstErr = err

					cancel()
				})
			}
		}(handler)
	}

	<-ctx.Done()
	waitGroup.Wait()

	e.stopOne.Do(func() {
		close(e.stop)
	})

	return firstErr
}
