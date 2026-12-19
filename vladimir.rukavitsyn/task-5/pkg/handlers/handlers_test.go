package handlers_test

import (
	"context"
	"testing"

	"github.com/RukavitsynVladimir/task-5/pkg/handlers"
	"github.com/stretchr/testify/require"
)

func TestSeparatorRoundRobin(t *testing.T) {
	t.Parallel()

	input := make(chan string, 4)
	first := make(chan string, 4)
	second := make(chan string, 4)

	for _, v := range []string{"a", "b", "c", "d"} {
		input <- v
	}

	close(input)

	err := handlers.SeparatorFunc(context.Background(), input, []chan string{first, second})
	require.NoError(t, err)

	require.Equal(t, "a", <-first)
	require.Equal(t, "c", <-first)
	require.Equal(t, "b", <-second)
	require.Equal(t, "d", <-second)
}

func TestMultiplexerFilters(t *testing.T) {
	t.Parallel()

	src1 := make(chan string, 2)
	src2 := make(chan string, 2)
	output := make(chan string, 4)

	src1 <- "keep1"
	src1 <- "skip no multiplexer"
	src2 <- "keep2"

	close(src1)
	close(src2)

	err := handlers.MultiplexerFunc(context.Background(), []chan string{src1, src2}, output)
	require.NoError(t, err)

	close(output)

	got := make(map[string]struct{})
	for v := range output {
		got[v] = struct{}{}
	}

	require.Equal(t, map[string]struct{}{"keep1": {}, "keep2": {}}, got)
}

func TestDecoratorKeepsExistingPrefix(t *testing.T) {
	t.Parallel()

	input := make(chan string, 2)
	output := make(chan string, 2)

	input <- "decorated: ready"
	input <- "plain"

	close(input)

	require.NoError(t, handlers.PrefixDecoratorFunc(context.Background(), input, output))
	require.Equal(t, "decorated: ready", <-output)
	require.Equal(t, "decorated: plain", <-output)
}
