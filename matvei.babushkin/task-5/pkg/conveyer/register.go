package conveyer

import "context"

func (p *Pipeline) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.checkRegistration()

	in := p.channel(input)
	out := p.channel(output)
	p.handlers = append(p.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (p *Pipeline) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.checkRegistration()

	in := p.channelList(inputs)
	out := p.channel(output)
	p.handlers = append(p.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (p *Pipeline) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.checkRegistration()

	in := p.channel(input)
	out := p.channelList(outputs)
	p.handlers = append(p.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (p *Pipeline) checkRegistration() {
	if p.started {
		panic("conveyer: register after Run")
	}
}

func (p *Pipeline) channel(name string) chan string {
	channel, exists := p.channels[name]
	if !exists {
		channel = make(chan string, p.size)
		p.channels[name] = channel
	}

	return channel
}

func (p *Pipeline) channelList(names []string) []chan string {
	channels := make([]chan string, len(names))
	for i, name := range names {
		channels[i] = p.channel(name)
	}

	return channels
}
