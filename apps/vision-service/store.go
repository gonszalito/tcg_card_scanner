package main

type hashStore struct {
	items map[string]uint64
}

func newHashStore() *hashStore {
	return &hashStore{
		items: make(map[string]uint64),
	}
}

func (s *hashStore) add(id string, hash uint64) {
	s.items[id] = hash
}

func (s *hashStore) nearest(query uint64) (bestID string, bestDist int, ok bool) {
	bestDist = 65
	for id, h := range s.items {
		d := hammingDistance(query, h)
		if d < bestDist {
			bestDist = d
			bestID = id
			ok = true
		}
	}
	return
}

