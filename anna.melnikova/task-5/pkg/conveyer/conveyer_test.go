package conveyer_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/g0disd3ad/task-5/pkg/conveyer"
	"github.com/g0disd3ad/task-5/pkg/handlers"
)

func TestPipelineFlow(t *testing.T) {
	t.Parallel()

	p := conveyer.New(4)
	p.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "dec")
	p.RegisterSeparator(handlers.SeparatorFunc, "dec", []string{"s1", "s2"})
	p.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"s1", "s2"}, "out")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runErrCh := make(chan error, 1)
	go func() {
		runErrCh <- p.Run(ctx)
	}()

	inputs := []string{"alpha", "decorated: beta", "skip no multiplexer", "gamma"}
	for _, msg := range inputs {
		if err := p.Send("in", msg); err != nil {
			t.Fatalf("unexpected Send error: %v", err)
		}
	}

	got := make(map[string]bool)
	for range 3 {
		val, err := p.Recv("out")
		if err != nil {
			t.Fatalf("unexpected Recv error: %v", err)
		}
		got[val] = true
	}

	want := []string{"decorated: alpha", "decorated: beta", "decorated: gamma"}
	for _, exp := range want {
		if !got[exp] {
			t.Errorf("missing expected value %q in %v", exp, got)
		}
	}

	cancel()

	if err := <-runErrCh; err != nil {
		t.Fatalf("expected nil after cancel, got: %v", err)
	}

	val, err := p.Recv("out")
	if err != nil {
		t.Fatalf("unexpected Recv error on closed channel: %v", err)
	}
	if val != conveyer.UndefinedValue {
		t.Fatalf("expected %q, got %q", conveyer.UndefinedValue, val)
	}
}

func TestPipelineDecoratorError(t *testing.T) {
	t.Parallel()

	p := conveyer.New(2)
	p.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "out")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	runErrCh := make(chan error, 1)
	go func() {
		runErrCh <- p.Run(ctx)
	}()

	if err := p.Send("in", "bad no decorator data"); err != nil {
		t.Fatalf("unexpected Send error: %v", err)
	}

	err := <-runErrCh
	if err == nil || !strings.Contains(err.Error(), "can't be decorated") {
		t.Fatalf("expected error containing %q, got: %v", "can't be decorated", err)
	}
}

func TestPipelineUnknownChannel(t *testing.T) {
	t.Parallel()

	p := conveyer.New(1)

	if err := p.Send("missing", "x"); err == nil || !strings.Contains(err.Error(), "chan not found") {
		t.Fatalf("expected chan not found on Send, got: %v", err)
	}

	if _, err := p.Recv("missing"); err == nil || !strings.Contains(err.Error(), "chan not found") {
		t.Fatalf("expected chan not found on Recv, got: %v", err)
	}
}
