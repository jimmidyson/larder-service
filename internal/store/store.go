// Package store keeps the larder's items in memory.
package store

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	larder "github.com/jimmidyson/larder-api"
)

// ErrNotFound is returned for an id no item has.
var ErrNotFound = errors.New("no such item")

// ErrNotEnough is returned when a consume asks for more than an item has left.
var ErrNotEnough = errors.New("not enough left")

// Store holds the items. Its methods are safe for concurrent use.
type Store struct {
	mu    sync.Mutex
	items map[string]larder.Item
	next  int
}

// New returns an empty store.
func New() *Store {
	return &Store{items: map[string]larder.Item{}}
}

// List returns every item, sorted by name and then by id.
func (s *Store) List() []larder.Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]larder.Item, 0, len(s.items))
	for _, it := range s.items {
		out = append(out, it)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := strings.ToLower(out[i].Name), strings.ToLower(out[j].Name)
		if a != b {
			return a < b
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// Get returns one item.
func (s *Store) Get(id string) (larder.Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.items[id]
	if !ok {
		return larder.Item{}, ErrNotFound
	}
	return it, nil
}

// Add stores a new item under a new id. The caller has validated it.
func (s *Store) Add(n larder.NewItem) larder.Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	it := larder.Item{
		ID:       fmt.Sprintf("itm-%d", s.next),
		Name:     strings.TrimSpace(n.Name),
		Quantity: n.Quantity,
		Unit:     n.Unit,
		Expires:  n.Expires,
	}
	s.items[it.ID] = it
	return it
}

// Consume takes quantity out of an item and returns what is left.
func (s *Store) Consume(id string, quantity int) (larder.Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.items[id]
	if !ok {
		return larder.Item{}, ErrNotFound
	}
	if quantity > it.Quantity {
		return larder.Item{}, fmt.Errorf("%w: only %d %s left", ErrNotEnough, it.Quantity, it.Unit)
	}
	it.Quantity -= quantity
	s.items[id] = it
	return it, nil
}

// Delete removes an item.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return ErrNotFound
	}
	delete(s.items, id)
	return nil
}
