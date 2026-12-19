package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Zahar-Z-V/task-5/pkg/conveyer"
	"github.com/Zahar-Z-V/task-5/pkg/handlers"
)

const bufSize = 16

func main() {
	conv := conveyer.New(bufSize)

	_ = conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	_ = conv.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"left", "right"})
	_ = conv.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"left", "right"}, "output")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runDone := make(chan error, 1)
	go func() {
		runDone <- conv.Run(ctx)
	}()

	items := []string{"hello", "world", "no multiplexer", "decorated: already"}
	for _, item := range items {
		if err := conv.Send("input", item); err != nil {
			fmt.Fprintln(os.Stderr, "send error:", err)

			return
		}
	}

	for range len(items) - 1 {
		out, err := conv.Recv("output")
		if err != nil {
			fmt.Fprintln(os.Stderr, "recv error:", err)

			return
		}

		if _, err := fmt.Fprintln(os.Stdout, out); err != nil {
			fmt.Fprintln(os.Stderr, "print error:", err)

			return
		}
	}

	cancel()

	if err := <-runDone; err != nil {
		fmt.Fprintln(os.Stderr, "run error:", err)
	}
}
