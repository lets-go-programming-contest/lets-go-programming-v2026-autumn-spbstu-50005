package handlers

import (
	"context"
	"errors"
	"strings"
)

const (
	decoratorPrefix  = "decorated: "
	skipDecoratorTag = "no decorator"
)

var ErrCannotDecorate = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case item, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(item, skipDecoratorTag) {
				return ErrCannotDecorate
			}

			if !strings.HasPrefix(item, decoratorPrefix) {
				item = decoratorPrefix + item
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- item:
			}
		}
	}
}
