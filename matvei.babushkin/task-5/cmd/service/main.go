package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Matvei-Babushkin/task-5/pkg/conveyer"
	"github.com/Matvei-Babushkin/task-5/pkg/handlers"
)

const (
	bufferSize  = 2
	demoTimeout = 2 * time.Second
)

var errMissingResult = errors.New("conveyer stopped before sending a result")

func main() {
	if err := runDemo(); err != nil {
		log.Fatal(err)
	}
}

func runDemo() error {
	pipeline := conveyer.New(bufferSize)
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"primary", "secondary"}, "merged")
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "merged", "decorated")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"odd", "even"})

	ctx, cancel := context.WithTimeout(context.Background(), demoTimeout)
	done := make(chan error, 1)

	go func() {
		done <- pipeline.Run(ctx)
	}()

	demoErr := printResults(pipeline)

	cancel()

	return errors.Join(demoErr, <-done)
}

func printResults(pipeline *conveyer.Pipeline) error {
	examples := []struct {
		input    string
		output   string
		messages []string
	}{
		{input: "primary", output: "odd", messages: []string{"goroutines"}},
		{input: "secondary", output: "even", messages: []string{"no multiplexer", "decorated: channels"}},
	}

	for _, example := range examples {
		for _, message := range example.messages {
			if err := pipeline.Send(example.input, message); err != nil {
				return fmt.Errorf("send to %q: %w", example.input, err)
			}
		}

		value, err := pipeline.Recv(example.output)
		if err != nil {
			return fmt.Errorf("receive from %q: %w", example.output, err)
		}

		if value == "undefined" {
			return errMissingResult
		}

		if _, err := fmt.Fprintf(os.Stdout, "%s: %s\n", example.output, value); err != nil {
			return fmt.Errorf("write result: %w", err)
		}
	}

	return nil
}
