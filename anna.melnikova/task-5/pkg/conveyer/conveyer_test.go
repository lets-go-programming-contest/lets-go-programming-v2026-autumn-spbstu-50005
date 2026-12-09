package conveyer_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/g0disd3ad/task-5/pkg/conveyer"
	"github.com/g0disd3ad/task-5/pkg/handlers"
)

func TestPipelineFlow(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(4)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "dec")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "dec", []string{"s1", "s2"})
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"s1", "s2"}, "out")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runErrCh := make(chan error, 1)
	go func() {
		runErrCh <- pipeline.Run(ctx)
	}()

	inputs := []string{"alpha", "decorated: beta", "skip no multiplexer", "gamma"}
	for _, msg := range inputs {
		require.NoError(t, pipeline.Send("in", msg))
	}

	got := make(map[string]bool)

	for range 3 {
		val, err := pipeline.Recv("out")
		require.NoError(t, err)

		got[val] = true
	}

	want := []string{"decorated: alpha", "decorated: beta", "decorated: gamma"}
	for _, exp := range want {
		require.True(t, got[exp])
	}

	cancel()

	require.NoError(t, <-runErrCh)

	val, err := pipeline.Recv("out")
	require.NoError(t, err)

	require.Equal(t, conveyer.UndefinedValue, val)
}

func TestPipelineDecoratorError(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(2)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "out")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	runErrCh := make(chan error, 1)
	go func() {
		runErrCh <- pipeline.Run(ctx)
	}()

	require.NoError(t, pipeline.Send("in", "bad no decorator data"))

	err := <-runErrCh
	require.ErrorContains(t, err, "can't be decorated")
}

func TestPipelineUnknownChannel(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(1)

	err := pipeline.Send("missing", "x")
	require.ErrorContains(t, err, "chan not found")

	_, err = pipeline.Recv("missing")
	require.ErrorContains(t, err, "chan not found")
}
