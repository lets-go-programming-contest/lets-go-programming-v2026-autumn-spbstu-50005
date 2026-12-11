package main

import (
	"context"
	"errors"
	"fmt"
	"log"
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
	c := conveyer.New(channelSize)
	c.RegisterDecorator(handlers.PrefixDecoratorFunc, inputChannel, "middle")
	c.RegisterSeparator(handlers.SeparatorFunc, "middle", []string{"first", "second"})
	c.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"first", "second"}, outputChannel)
	return c
}

func exchange(c *conveyer.Conveyer) error {
	messages := []string{"hello", "decorated: Go", "pipeline"}
	for _, message := range messages {
		if err := c.Send(inputChannel, message); err != nil {
			return err
		}
	}
	if err := c.Send(inputChannel, "no multiplexer"); err != nil {
		return err
	}
	for range messages {
		value, err := c.Recv(outputChannel)
		if err != nil {
			return err
		}
		if value == conveyer.Undefined {
			return errIncompleteDemo
		}
		fmt.Println(value)
	}
	return nil
}

func run() error {
	c := newDemo()
	ctx, cancel := context.WithTimeout(context.Background(), demoTimeout)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- c.Run(ctx)
	}()

	exchangeErr := exchange(c)
	cancel()
	if err := <-done; err != nil {
		return err
	}
	if exchangeErr != nil {
		return exchangeErr
	}
	value, err := c.Recv(outputChannel)
	if err != nil {
		return err
	}
	fmt.Println(value)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
