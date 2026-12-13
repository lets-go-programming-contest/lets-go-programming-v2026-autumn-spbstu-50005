package main

import (
	"context"
	"fmt"
	"os"

	"github.com/EfimovDD06/task-5/pkg/conveyer"
	"github.com/EfimovDD06/task-5/pkg/handlers"
)

func main() {
	pipeline := conveyer.New(16)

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

	for i := 0; i < len(inputs)-1; i++ {
		line, err := pipeline.Recv("output")
		if err != nil {
			fmt.Fprintln(os.Stderr, "recv error:", err)
			return
		}
		fmt.Println(line)
	}

	cancel()

	if err := <-runResult; err != nil {
		fmt.Fprintln(os.Stderr, "run error:", err)
	}
}
