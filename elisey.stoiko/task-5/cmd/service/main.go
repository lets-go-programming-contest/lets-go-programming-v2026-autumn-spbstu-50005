package main

import (
	"context"
	"fmt"

	"github.com/estoiko/task-5/pkg/conveyer"
	"github.com/estoiko/task-5/pkg/handlers"
)

func main() {
	c := conveyer.New(8)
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
			fmt.Println("Send:", err)
			cancel()
			<-runDone
			return
		}
	}

	for i := 0; i < 3; i++ {
		value, err := c.Recv("output")
		if err != nil {
			fmt.Println("Recv:", err)
			cancel()
			<-runDone
			return
		}
		fmt.Println(value)
	}

	cancel()
	if err := <-runDone; err != nil {
		fmt.Println("Run:", err)
		return
	}

	value, err := c.Recv("output")
	if err != nil {
		fmt.Println("Recv:", err)
		return
	}
	fmt.Println(value)
}
