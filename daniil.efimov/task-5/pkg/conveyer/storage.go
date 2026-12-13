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
		channels: make(map[string]chan string),
		capacity: capacity,
	}
}

func (s *channelStore) get(name string) chan string {
	s.mu.Lock()
	defer s.mu.Unlock()

	ch, ok := s.channels[name]
	if !ok {
		ch = make(chan string, s.capacity)
		s.channels[name] = ch
	}

	return ch
}

func (s *channelStore) getMany(names []string) []chan string {
	s.mu.Lock()
	defer s.mu.Unlock()

	res := make([]chan string, len(names))
	for i, name := range names {
		ch, ok := s.channels[name]
		if !ok {
			ch = make(chan string, s.capacity)
			s.channels[name] = ch
		}
		res[i] = ch
	}

	return res
}

func (s *channelStore) closeAll() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, ch := range s.channels {
		close(ch)
	}
}
