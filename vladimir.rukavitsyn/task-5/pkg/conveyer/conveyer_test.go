package conveyer_test

import (
	"context"
	"testing"
	"time"

	"github.com/RukavitsynVladimir/task-5/pkg/conveyer"
	"github.com/RukavitsynVladimir/task-5/pkg/handlers"
	"github.com/stretchr/testify/require"
)

func TestFullChain(t *testing.T) {
	t.Parallel()

	conv := conveyer.New(4)
	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "raw", "pref")
	conv.RegisterSeparator(handlers.SeparatorFunc, "pref", []string{"left", "right"})
	conv.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"left", "right"}, "final")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)

	go func() {
		done <- conv.Run(ctx)
	}()

	for _, msg := range []string{"one", "decorated: two", "drop no multiplexer", "three"} {
		require.NoError(t, conv.Send("raw", msg))
	}

	received := make(map[string]struct{})

	for range 3 {
		value, err := conv.Recv("final")
		require.NoError(t, err)

		received[value] = struct{}{}
	}

	require.Len(t, received, 3)
	require.Contains(t, received, "decorated: one")
	require.Contains(t, received, "decorated: two")
	require.Contains(t, received, "decorated: three")

	cancel()
	require.NoError(t, <-done)

	value, err := conv.Recv("final")
	require.NoError(t, err)
	require.Equal(t, conveyer.UndefinedValue, value)
}

func TestHandlerErrorStopsRun(t *testing.T) {
	t.Parallel()

	conv := conveyer.New(2)
	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "raw", "pref")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	done := make(chan error, 1)

	go func() {
		done <- conv.Run(ctx)
	}()

	require.NoError(t, conv.Send("raw", "value with no decorator inside"))
	require.ErrorContains(t, <-done, "can't be decorated")
}

func TestUnknownChannels(t *testing.T) {
	t.Parallel()

	conv := conveyer.New(1)

	require.ErrorIs(t, conv.Send("nope", "x"), conveyer.ErrChanNotFound)

	_, err := conv.Recv("nope")
	require.ErrorIs(t, err, conveyer.ErrChanNotFound)
}

func TestRunWithoutHandlers(t *testing.T) {
	t.Parallel()

	conv := conveyer.New(1)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	require.NoError(t, conv.Run(ctx))
}
