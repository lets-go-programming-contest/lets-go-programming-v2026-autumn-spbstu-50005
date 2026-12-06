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
	conveyerInstance := conveyer.New(channelBufferSize)
	conveyerInstance.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	conveyerInstance.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"left", "right"})
	conveyerInstance.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"left", "right"}, "output")

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)

	go func() {
		runDone <- conveyerInstance.Run(ctx)
	}()

	inputs := []string{"hello", "from", "Go", "no multiplexer"}
	for _, input := range inputs {
		if err := conveyerInstance.Send("input", input); err != nil {
			fmt.Fprintln(os.Stderr, "Send:", err)
			cancel()
			<-runDone

			return
		}
	}

	for range 3 {
		value, err := conveyerInstance.Recv("output")

		if err != nil {
			fmt.Fprintln(os.Stderr, "Recv:", err)
			cancel()
			<-runDone

			return
		}

		if _, err := fmt.Fprintln(os.Stdout, value); err != nil {
			fmt.Fprintln(os.Stderr, "Write:", err)
			cancel()
			<-runDone

			return
		}
	}

	cancel()

	if err := <-runDone; err != nil {
		fmt.Fprintln(os.Stderr, "Run:", err)

		return
	}

	value, err := conveyerInstance.Recv("output")

	if err != nil {
		fmt.Fprintln(os.Stderr, "Recv:", err)

		return
	}

	if _, err := fmt.Fprintln(os.Stdout, value); err != nil {
		fmt.Fprintln(os.Stderr, "Write:", err)
	}
}
