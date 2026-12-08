package main

import (
	"context"
	"fmt"
	"log"

	"github.com/g0disd3ad/task-5/pkg/conveyer"
	"github.com/g0disd3ad/task-5/pkg/handlers"
)

const (
	bufSize       = 4
	expectedCount = 3
)

func main() {
	pipeline := conveyer.New(bufSize)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "raw", "decorated")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"branchA", "branchB"})
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"branchA", "branchB"}, "result")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- pipeline.Run(ctx)
	}()

	messages := []string{
		"first message",
		"decorated: already prefixed",
		"ignored no multiplexer",
		"last message",
	}

	for _, msg := range messages {
		if err := pipeline.Send("raw", msg); err != nil {
			log.Printf("send failed: %v", err)
			return
		}
	}

	for range expectedCount {
		val, err := pipeline.Recv("result")
		if err != nil {
			log.Printf("recv failed: %v", err)
			return
		}
		fmt.Println(val)
	}

	cancel()

	if err := <-errCh; err != nil {
		log.Printf("pipeline stopped with error: %v", err)
		return
	}

	val, err := pipeline.Recv("result")
	if err != nil {
		log.Printf("recv after close failed: %v", err)
		return
	}
	fmt.Println("after close:", val)
}
