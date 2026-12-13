package main
 
import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
 
	"github.com/AlEx-Truno/task-5/pkg/conveyer"
	"github.com/AlEx-Truno/task-5/pkg/handlers"
)
 
const bufferSize = 10
 
func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
 
func run(source io.Reader, sink io.Writer) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
 
	pipeline := conveyer.New(bufferSize)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"left", "right"})
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"left", "right"}, "output")
 
	runResult := make(chan error, 1)
 
	go func() {
		runResult <- pipeline.Run(ctx)
	}()
 
	expected, err := sendLines(pipeline, source)
	if err != nil {
		return err
	}
 
	results := make(chan string)
 
	go receive(pipeline, results)
 
	for received := 0; received < expected; {
		select {
		case value := <-results:
			if _, err := fmt.Fprintln(sink, value); err != nil {
				return fmt.Errorf("write: %w", err)
			}
 
			received++
		case result := <-runResult:
			return result
		}
	}
 
	stop()
 
	return <-runResult
}
 
func sendLines(pipeline *conveyer.Conveyer, source io.Reader) (int, error) {
	expected := 0
 
	scanner := bufio.NewScanner(source)
 
	for scanner.Scan() {
		line := scanner.Text()
 
		if err := pipeline.Send("input", line); err != nil {
			return 0, fmt.Errorf("send: %w", err)
		}
 
		if !strings.Contains(line, "no multiplexer") {
			expected++
		}
	}
 
	if err := scanner.Err(); err != nil {
		return 0, fmt.Errorf("read: %w", err)
	}
 
	return expected, nil
}
 
func receive(pipeline *conveyer.Conveyer, results chan<- string) {
	for {
		value, err := pipeline.Recv("output")
		if err != nil {
			return
		}
 
		results <- value
	}
}
 
