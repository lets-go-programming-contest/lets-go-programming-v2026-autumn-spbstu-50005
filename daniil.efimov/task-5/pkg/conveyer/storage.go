package conveyer

import "sync"

type channelStore struct {
	mu       sync.RWMutex
	channels map[string]chan string
	capacity int
}

func newChannelStore(capacity int) *channelStore {
	if capacity < 0 {
		capacity = 0
	}

	return &channelStore{
		mu:       sync.RWMutex{},
		channels: make(map[string]chan string),
		capacity: capacity,
	}
}

func (s *channelStore) get(name string) chan string {
	s.mu.Lock()
	defer s.mu.Unlock()

	channel, ok := s.channels[name]
	if !ok {
		channel = make(chan string, s.capacity)
		s.channels[name] = channel
	}

	return channel
}

func (s *channelStore) lookup(name string) (chan string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	channel, ok := s.channels[name]
	if !ok {
		return nil, ErrChanNotFound
	}

	return channel, nil
}

func (s *channelStore) getMany(names []string) []chan string {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]chan string, len(names))

	for index, name := range names {
		channel, ok := s.channels[name]
		if !ok {
			channel = make(chan string, s.capacity)
			s.channels[name] = channel
		}

		result[index] = channel
	}

	return result
}

func (s *channelStore) closeAll() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, channel := range s.channels {
		close(channel)
	}
}
