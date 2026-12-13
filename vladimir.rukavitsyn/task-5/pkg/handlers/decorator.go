package handlers

import (
	"context"
	"errors"
	"strings"
)

const (
	decoratedPrefix = "decorated: "
	noDecoratorMark = "no decorator"
)

var ErrCannotDecorate = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case value, open := <-input:
			if !open {
				return nil
			}

			if strings.Contains(value, noDecoratorMark) {
				return ErrCannotDecorate
			}

			if !strings.HasPrefix(value, decoratedPrefix) {
				value = decoratedPrefix + value
			}

			if !push(ctx, output, value) {
				return nil
			}
		}
	}
}

func push(ctx context.Context, output chan string, value string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- value:
		return true
	}
}
