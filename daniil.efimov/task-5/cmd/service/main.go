package main

import (
	"context"
	"fmt"
	"os"

	"github.com/EfimovDD06/task-5/pkg/conveyer"
	"github.com/EfimovDD06/task-5/pkg/handlers"
)

const channelSize = 16

func main() {
	pipeline := conveyer.New(channelSize)

	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"first", "second"})
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"first", "second"}, "output")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runResult := make(chan error, 1)

	go func() {
		runResult <- pipeline.Run(ctx)
	}()

	inputs := []string{"hello", "world", "no multiplexer here", "decorated: already"}

	for _, line := range inputs {
		if err := pipeline.Send("input", line); err != nil {
			fmt.Fprintln(os.Stderr, "send error:", err)

			return
		}
	}

	for range len(inputs) - 1 {
		line, err := pipeline.Recv("output")
		if err != nil {
			fmt.Fprintln(os.Stderr, "recv error:", err)

			return
		}

		if _, err := fmt.Fprintln(os.Stdout, line); err != nil {
			fmt.Fprintln(os.Stderr, "write error:", err)

			return
		}
	}

	cancel()

	if err := <-runResult; err != nil {
		fmt.Fprintln(os.Stderr, "run error:", err)
	}
}
