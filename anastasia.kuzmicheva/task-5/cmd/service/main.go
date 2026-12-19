package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/kuzmicheva-as/task-5/pkg/conveyer"
	"github.com/kuzmicheva-as/task-5/pkg/handlers"
)

const (
	bufCapacity = 12
	execLimit   = 3 * time.Second
	srcStream   = "source_data"
	midStream   = "prefixed_data"
	sinkStream  = "final_data"
)

func main() {
	if err := start(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func start() error {
	ctx, stop := context.WithTimeout(context.Background(), execLimit)
	defer stop()

	flow := conveyer.New(bufCapacity)
	flow.RegisterDecorator(handlers.PrefixDecoratorFunc, srcStream, midStream)
	flow.RegisterSeparator(handlers.SeparatorFunc, midStream, []string{"branch_a", "branch_b"})
	flow.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"branch_a", "branch_b"}, sinkStream)

	workerErr := make(chan error, 1)

	go func() {
		workerErr <- flow.Run(ctx)
	}()

	payloads := []string{"alpha", "decorated: beta", "no multiplexer", "gamma"}

	for _, item := range payloads {
		if err := flow.Send(srcStream, item); err != nil {
			return fmt.Errorf("send %q: %w", item, err)
		}
	}

	for range 3 {
		out, err := flow.Recv(sinkStream)
		if err != nil {
			return fmt.Errorf("recv active: %w", err)
		}

		if _, err := fmt.Fprintln(os.Stdout, out); err != nil {
			return fmt.Errorf("print active: %w", err)
		}
	}

	stop()

	if err := <-workerErr; err != nil {
		return fmt.Errorf("conveyer stop: %w", err)
	}

	closedVal, err := flow.Recv(sinkStream)
	if err != nil {
		return fmt.Errorf("recv closed: %w", err)
	}

	if _, err := fmt.Fprintln(os.Stdout, closedVal); err != nil {
		return fmt.Errorf("print closed: %w", err)
	}

	return nil
}
