package conveyer

import "context"

func (c *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	src := c.channelFor(input)
	dst := c.channelFor(output)

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return handler(ctx, src, dst)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	sources := c.channelsFor(inputs)
	dst := c.channelFor(output)

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return handler(ctx, sources, dst)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	src := c.channelFor(input)
	targets := c.channelsFor(outputs)

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return handler(ctx, src, targets)
	})
}

func (c *Conveyer) channelsFor(ids []string) []chan string {
	result := make([]chan string, 0, len(ids))

	for _, id := range ids {
		result = append(result, c.channelFor(id))
	}

	return result
}
