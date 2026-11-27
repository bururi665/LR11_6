package main

import (
	"sort"
	"sync"
)

// Item — запись каталога (product).
type Item struct {
	ID    int      `json:"id"`
	Name  string   `json:"name" binding:"required,min=2,max=100"`
	Attr  string   `json:"sku" binding:"required,min=2,max=100"`
	Price float64  `json:"price" binding:"required,gt=0"`
	Tags  []string `json:"tags" binding:"omitempty,dive,min=1,max=30"`
}

type Store struct {
	mu     sync.RWMutex
	nextID int
	items  map[int]Item
}

func NewStore() *Store {
	return &Store{nextID: 1, items: map[int]Item{}}
}

func (s *Store) Add(it Item) Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	it.ID = s.nextID
	s.nextID++
	s.items[it.ID] = it
	return it
}

func (s *Store) Get(id int) (Item, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	it, ok := s.items[id]
	return it, ok
}

func (s *Store) List() []Item {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Item, 0, len(s.items))
	for _, it := range s.items {
		out = append(out, it)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
