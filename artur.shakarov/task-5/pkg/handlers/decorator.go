package handlers

import (
	"context"
	"errors"
	"strings"
)

const decoratedPrefix = "decorated: "

var errNotDecoratable = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, open := <-input:
			if !open {
				return nil
			}

			if strings.Contains(data, "no decorator") {
				return errNotDecoratable
			}

			if !strings.HasPrefix(data, decoratedPrefix) {
				data = decoratedPrefix + data
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- data:
			}
		}
	}
}
