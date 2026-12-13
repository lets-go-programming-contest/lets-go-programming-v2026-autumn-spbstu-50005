package main

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/sidorenkoanastasia-ca/task-5/pkg/conveyer"
	"github.com/sidorenkoanastasia-ca/task-5/pkg/handlers"
)

const (
	channelSize     = 10
	timeoutDuration = 2 * time.Second
)

func main() {
	conv, err := conveyer.New(channelSize)
	if err != nil {
		log.Printf("Failed to create conveyer: %v", err)
		return
	}
	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	conv.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"chan1", "chan2"})
	conv.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"chan1", "chan2"}, "output")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runError := make(chan error, 1)

	go func() {
		runError <- conv.Run(ctx)
	}()

	inputData := []string{
		"hello",
		"Go",
		"world",
		"task5",
		"no decorated lalala",
		"no multiplexer done",
	}

	for _, data := range inputData {
		if err := conv.Send("input", data); err != nil {
			log.Printf("Send error: %v", err)

			cancel()

			return
		}
	}

	for range len(inputData) - 1 {
		result, err := conv.Recv("output")
		if err != nil {
			log.Printf("Recv error: %v", err)

			cancel()

			return
		}

		log.Printf("Received: %s\n", result)
	}

	cancel()

	select {
	case err := <-runError:
		if err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("Run error: %v", err)
		}
	case <-time.After(timeoutDuration):
		log.Println("Conveyer didn't stop in time")
	}
}
