package store

import (
	"errors"
	"strings"
	"testing"

	larder "github.com/jimmidyson/larder-api"
)

func TestAddListGetDelete(t *testing.T) {
	s := New()
	milk := s.Add(larder.NewItem{Name: " oat milk ", Quantity: 1000, Unit: larder.UnitMillilitre, Expires: "2026-03-09"})
	eggs := s.Add(larder.NewItem{Name: "Eggs", Quantity: 6, Unit: larder.UnitPiece})
	if milk.ID == eggs.ID || milk.Name != "oat milk" {
		t.Fatalf("got %+v and %+v", milk, eggs)
	}
	// Sorted by name, whatever the case.
	if got := s.List(); len(got) != 2 || got[0].ID != eggs.ID || got[1].ID != milk.ID {
		t.Fatalf("List: %+v", got)
	}
	if got, err := s.Get(milk.ID); err != nil || got != milk {
		t.Fatalf("Get: %+v, %v", got, err)
	}
	if err := s.Delete(eggs.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(eggs.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get after Delete: %v", err)
	}
	if err := s.Delete(eggs.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second Delete: %v", err)
	}
}

func TestConsume(t *testing.T) {
	s := New()
	eggs := s.Add(larder.NewItem{Name: "Eggs", Quantity: 6, Unit: larder.UnitPiece})
	left, err := s.Consume(eggs.ID, 2)
	if err != nil || left.Quantity != 4 {
		t.Fatalf("got %+v, %v", left, err)
	}
	if got, _ := s.Get(eggs.ID); got.Quantity != 4 {
		t.Fatalf("stored %+v", got)
	}
	if _, err := s.Consume("itm-99", 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing item: %v", err)
	}
}

func TestConsumeMoreThanLeft(t *testing.T) {
	s := New()
	eggs := s.Add(larder.NewItem{Name: "Eggs", Quantity: 6, Unit: larder.UnitPiece})
	_, err := s.Consume(eggs.ID, 10)
	if !errors.Is(err, ErrNotEnough) || !strings.Contains(err.Error(), "6") {
		t.Fatalf("got %v", err)
	}
	if got, _ := s.Get(eggs.ID); got.Quantity != 6 {
		t.Fatalf("stored %+v", got)
	}
	left, err := s.Consume(eggs.ID, 6)
	if err != nil || left.Quantity != 0 {
		t.Fatalf("got %+v, %v", left, err)
	}
	if got, _ := s.Get(eggs.ID); got.Quantity != 0 {
		t.Fatalf("stored %+v", got)
	}
	if _, err := s.Consume(eggs.ID, 1); !errors.Is(err, ErrNotEnough) {
		t.Fatalf("from zero: %v", err)
	}
	if got, _ := s.Get(eggs.ID); got.Quantity != 0 {
		t.Fatalf("stored %+v", got)
	}
}
