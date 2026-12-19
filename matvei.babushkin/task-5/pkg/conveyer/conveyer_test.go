package conveyer_test

import (
	"context"
	"testing"
	"time"

	"github.com/Matvei-Babushkin/task-5/pkg/conveyer"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"
)

func TestSendDuringShutdown(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(0)
	pipeline.RegisterDecorator(func(ctx context.Context, _, _ chan string) error {
		<-ctx.Done()

		return nil
	}, "input", "output")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var calls errgroup.Group

	calls.Go(func() error {
		return pipeline.Run(ctx)
	})

	started := make(chan struct{})

	calls.Go(func() error {
		close(started)

		return pipeline.Send("input", "pending")
	})

	<-started
	cancel()

	finished := make(chan error, 1)
	go func() {
		finished <- calls.Wait()
	}()

	select {
	case err := <-finished:
		require.EqualError(t, err, "conveyer stopped")
	case <-time.After(time.Second):
		t.Fatal("Send or Run is still blocked after cancellation")
	}
}
