package main

import (
	"context"
	"fmt"
	"time"

	"github.com/sidorenkoanastasia-ca/task-5/pkg/conveyer"
	"github.com/sidorenkoanastasia-ca/task-5/pkg/handlers"
)

func main() {
	conveyer := conveyer.New(10)
	conveyer.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	conveyer.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"chan1", "chan2"})
	conveyer.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"chan1", "chan2"}, "output")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runError := make(chan error, 1)
	go func() {
		runError <- conveyer.Run(ctx)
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
		if err := conveyer.Send("input", data); err != nil {
			fmt.Println("Send error: ", err)
			cancel()

			return
		}
	}

	for i := 0; i < len(inputData)-1; i++ {
		result, err := conveyer.Recv("output")
		if err != nil {
			fmt.Println("Recv error: ", err)
			cancel()

			return
		}

		fmt.Println("Received: ", result)
	}

	cancel()

	select {
	case err := <-runError:
		if err != nil && err != context.Canceled {
			fmt.Println("Run error: ", err)
		}
	case <-time.After(2 * time.Second):
		fmt.Println("Conveyer didn't stop in time")
	}
}
