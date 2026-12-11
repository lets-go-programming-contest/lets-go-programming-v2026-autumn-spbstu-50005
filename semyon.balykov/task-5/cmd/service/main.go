package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/sbalyk/task-5/pkg/conveyer"
	"github.com/sbalyk/task-5/pkg/handlers"
)

const (
	channelSize   = 8
	demoTimeout   = 5 * time.Second
	inputChannel  = "input"
	outputChannel = "output"
)

var errIncompleteDemo = errors.New("conveyer stopped before all results arrived")

func newDemo() *conveyer.Conveyer {
	pipeline := conveyer.New(channelSize)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, inputChannel, "middle")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "middle", []string{"first", "second"})
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"first", "second"}, outputChannel)

	return pipeline
}

func exchange(pipeline *conveyer.Conveyer) error {
	messages := []string{"hello", "decorated: Go", "pipeline"}
	for _, message := range messages {
		if err := pipeline.Send(inputChannel, message); err != nil {
			return fmt.Errorf("send message: %w", err)
		}
	}

	if err := pipeline.Send(inputChannel, "no multiplexer"); err != nil {
		return fmt.Errorf("send filtered message: %w", err)
	}

	for range messages {
		value, err := pipeline.Recv(outputChannel)
		if err != nil {
			return fmt.Errorf("receive message: %w", err)
		}

		if value == conveyer.Undefined {
			return errIncompleteDemo
		}

		if _, err := fmt.Fprintln(os.Stdout, value); err != nil {
			return fmt.Errorf("write message: %w", err)
		}
	}

	return nil
}

func run() error {
	pipeline := newDemo()

	ctx, cancel := context.WithTimeout(context.Background(), demoTimeout)
	defer cancel()

	done := make(chan error, 1)

	go func() {
		done <- pipeline.Run(ctx)
	}()

	exchangeErr := exchange(pipeline)

	cancel()

	if err := <-done; err != nil {
		return fmt.Errorf("run conveyer: %w", err)
	}

	if exchangeErr != nil {
		return exchangeErr
	}

	value, err := pipeline.Recv(outputChannel)
	if err != nil {
		return fmt.Errorf("receive after shutdown: %w", err)
	}

	if _, err := fmt.Fprintln(os.Stdout, value); err != nil {
		return fmt.Errorf("write final message: %w", err)
	}

	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
