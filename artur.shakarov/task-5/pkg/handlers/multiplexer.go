package handlers

import (
	"context"
	"reflect"
	"strings"
)

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	cases := []reflect.SelectCase{
		{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(ctx.Done()), Send: reflect.Value{}},
	}

	for _, input := range inputs {
		if input != nil {
			cases = append(cases, reflect.SelectCase{
				Dir:  reflect.SelectRecv,
				Chan: reflect.ValueOf(input),
				Send: reflect.Value{},
			})
		}
	}

	remaining := len(cases) - 1

	for remaining > 0 {
		index, value, open := reflect.Select(cases)
		if index == 0 {
			return nil
		}

		if !open {
			cases[index].Chan = reflect.ValueOf((chan string)(nil))
			remaining--

			continue
		}

		data := value.String()
		if strings.Contains(data, "no multiplexer") {
			continue
		}

		select {
		case <-ctx.Done():
			return nil
		case output <- data:
		}
	}

	return nil
}
