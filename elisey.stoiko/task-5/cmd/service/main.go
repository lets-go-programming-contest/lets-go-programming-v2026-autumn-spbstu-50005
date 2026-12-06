package main

import (
	"context"
	"fmt"
	"os"

	"github.com/estoiko/task-5/pkg/conveyer"
	"github.com/estoiko/task-5/pkg/handlers"
)

const channelBufferSize = 8

func main() {
	c := conveyer.New(channelBufferSize)
	c.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	c.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"left", "right"})
	c.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"left", "right"}, "output")

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)

	go func() {
		runDone <- c.Run(ctx)
	}()

	inputs := []string{"hello", "from", "Go", "no multiplexer"}
	for _, input := range inputs {
		if err := c.Send("input", input); err != nil {
			fmt.Fprintln(os.Stderr, "Send:", err)
			cancel()
			<-runDone
			return
		}
	}

	for range 3 {
		value, err := c.Recv("output")
		if err != nil {
			fmt.Fprintln(os.Stderr, "Recv:", err)
			cancel()
			<-runDone
			return
		}
		fmt.Fprintln(os.Stdout, value)
	}

	cancel()

	if err := <-runDone; err != nil {
		fmt.Fprintln(os.Stderr, "Run:", err)
		return
	}

	value, err := c.Recv("output")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Recv:", err)
		return
	}
	fmt.Fprintln(os.Stdout, value)
}
