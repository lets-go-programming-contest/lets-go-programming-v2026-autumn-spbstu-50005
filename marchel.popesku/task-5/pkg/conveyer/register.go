package conveyer

import "context"

func (c *Conveyer) RegisterDecorator(fn func(context.Context, chan string, chan string) error, input, output string) {
	c.register([]string{input}, []string{output}, func(ctx context.Context, in, out []chan string) error {
		return fn(ctx, in[0], out[0])
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(context.Context, []chan string, chan string) error, inputs []string, output string,
) {
	c.register(inputs, []string{output}, func(ctx context.Context, in, out []chan string) error {
		return fn(ctx, in, out[0])
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(context.Context, chan string, []chan string) error, input string, outputs []string,
) {
	c.register([]string{input}, outputs, func(ctx context.Context, in, out []chan string) error {
		return fn(ctx, in[0], out)
	})
}

func (c *Conveyer) register(
	inputs, outputs []string,
	handler func(context.Context, []chan string, []chan string) error,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	in := c.bindChannels(inputs)
	out := c.bindChannels(outputs)

	c.stages = append(c.stages, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) bindChannels(names []string) []chan string {
	channels := make([]chan string, len(names))
	for index, name := range names {
		channel, exists := c.channels[name]
		if !exists {
			channel = make(chan string, c.size)
			c.channels[name] = channel
		}

		channels[index] = channel
	}

	return channels
}
