package handlers
 
import (
	"context"
	"errors"
	"strings"
)
 
const decoratedPrefix = "decorated: "
 
var (
	ErrCantBeDecorated = errors.New("can't be decorated")
	ErrNoOutputs       = errors.New("separator: no outputs")
)
 
func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case value, open := <-input:
			if !open {
				return nil
			}
 
			if strings.Contains(value, "no decorator") {
				return ErrCantBeDecorated
			}
 
			if !strings.HasPrefix(value, decoratedPrefix) {
				value = decoratedPrefix + value
			}
 
			select {
			case <-ctx.Done():
				return nil
			case output <- value:
			}
		}
	}
}
 
func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return ErrNoOutputs
	}
 
	index := 0
 
	for {
		select {
		case <-ctx.Done():
			return nil
		case value, open := <-input:
			if !open {
				return nil
			}
 
			select {
			case <-ctx.Done():
				return nil
			case outputs[index] <- value:
			}
 
			index = (index + 1) % len(outputs)
		}
	}
}
 
func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	finished := make(chan struct{}, len(inputs))
 
	for _, input := range inputs {
		go forward(ctx, input, output, finished)
	}
 
	for range inputs {
		<-finished
	}
 
	return nil
}
 
func forward(ctx context.Context, input chan string, output chan string, finished chan<- struct{}) {
	defer func() {
		finished <- struct{}{}
	}()
 
	for {
		select {
		case <-ctx.Done():
			return
		case value, open := <-input:
			if !open {
				return
			}
 
			if strings.Contains(value, "no multiplexer") {
				continue
			}
 
			select {
			case <-ctx.Done():
				return
			case output <- value:
			}
		}
	}
}
 