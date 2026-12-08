package conveyer

import "context"

func (p *Pipeline) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	p.mu.Lock()
	defer p.mu.Unlock()

	inCh := p.ensureChannelLocked(input)
	outCh := p.ensureChannelLocked(output)

	p.workers = append(p.workers, func(ctx context.Context) error {
		return fn(ctx, inCh, outCh)
	})
}

func (p *Pipeline) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	p.mu.Lock()
	defer p.mu.Unlock()

	inChs := make([]chan string, 0, len(inputs))
	for _, id := range inputs {
		inChs = append(inChs, p.ensureChannelLocked(id))
	}

	outCh := p.ensureChannelLocked(output)

	p.workers = append(p.workers, func(ctx context.Context) error {
		return fn(ctx, inChs, outCh)
	})
}

func (p *Pipeline) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	p.mu.Lock()
	defer p.mu.Unlock()

	inCh := p.ensureChannelLocked(input)

	outChs := make([]chan string, 0, len(outputs))
	for _, id := range outputs {
		outChs = append(outChs, p.ensureChannelLocked(id))
	}

	p.workers = append(p.workers, func(ctx context.Context) error {
		return fn(ctx, inCh, outChs)
	})
}
