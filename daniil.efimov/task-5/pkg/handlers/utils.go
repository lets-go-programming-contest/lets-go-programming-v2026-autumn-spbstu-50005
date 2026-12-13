package handlers

import (
	"context"
	"strings"
)

func trySend(ctx context.Context, channel chan string, data string) bool {
	select {
	case <-ctx.Done():
		return false
	case channel <- data:
		return true
	}
}

func hasBannedWord(data, word string) bool {
	return strings.Contains(data, word)
}

func ensurePrefix(data, prefix string) string {
	if strings.HasPrefix(data, prefix) {
		return data
	}

	return prefix + data
}
