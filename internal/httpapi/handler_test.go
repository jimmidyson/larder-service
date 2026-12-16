package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	larder "github.com/jimmidyson/larder-api"

	"github.com/jimmidyson/larder-service/internal/store"
)

// serve starts the service and returns the contract's own client for it:
// the tests call the service the way its users do.
func serve(t *testing.T) (*larder.Client, string) {
	t.Helper()
	srv := httptest.NewServer(New(store.New()))
	t.Cleanup(srv.Close)
	return &larder.Client{BaseURL: srv.URL}, srv.URL
}

func wantProblem(t *testing.T, err error, status int, kind string) {
	t.Helper()
	var p *larder.Problem
	if !errors.As(err, &p) || p.Status != status || p.Type != kind {
		t.Fatalf("got %v, want a %d problem of type %s", err, status, kind)
	}
}

func TestItems(t *testing.T) {
	c, _ := serve(t)
	ctx := context.Background()
	if items, err := c.List(ctx); err != nil || len(items) != 0 {
		t.Fatalf("an empty larder lists %v, %v", items, err)
	}
	milk, err := c.Create(ctx, larder.NewItem{Name: "Oat milk", Quantity: 1000, Unit: larder.UnitMillilitre, Expires: "2026-03-09"})
	if err != nil || milk.ID == "" || milk.Expires != "2026-03-09" {
		t.Fatalf("Create: %+v, %v", milk, err)
	}
	eggs, err := c.Create(ctx, larder.NewItem{Name: "Eggs", Quantity: 6, Unit: larder.UnitPiece})
	if err != nil {
		t.Fatal(err)
	}
	items, err := c.List(ctx)
	if err != nil || len(items) != 2 || items[0].Name != "Eggs" {
		t.Fatalf("List: %+v, %v", items, err)
	}
	left, err := c.Consume(ctx, eggs.ID, 2)
	if err != nil || left.Quantity != 4 {
		t.Fatalf("Consume: %+v, %v", left, err)
	}
	if got, err := c.Get(ctx, eggs.ID); err != nil || got.Quantity != 4 {
		t.Fatalf("Get: %+v, %v", got, err)
	}
	if err := c.Delete(ctx, milk.ID); err != nil {
		t.Fatal(err)
	}
	_, err = c.Get(ctx, milk.ID)
	wantProblem(t, err, http.StatusNotFound, problemNotFound)
}

func TestInvalidRequests(t *testing.T) {
	c, url := serve(t)
	ctx := context.Background()
	_, err := c.Create(ctx, larder.NewItem{Name: "", Quantity: 1, Unit: "dozen"})
	wantProblem(t, err, http.StatusBadRequest, problemInvalid)
	eggs, _ := c.Create(ctx, larder.NewItem{Name: "Eggs", Quantity: 6, Unit: larder.UnitPiece})
	_, err = c.Consume(ctx, eggs.ID, 0)
	wantProblem(t, err, http.StatusBadRequest, problemInvalid)
	_, err = c.Consume(ctx, "itm-99", 1)
	wantProblem(t, err, http.StatusNotFound, problemNotFound)

	// A field the contract does not name is refused, not ignored.
	resp, err := http.Post(url+"/items", "application/json", strings.NewReader(`{"name":"Eggs","quantity":6,"unit":"piece","colour":"brown"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest || resp.Header.Get("Content-Type") != "application/problem+json" {
		t.Fatalf("an unknown field: %s, %s", resp.Status, resp.Header.Get("Content-Type"))
	}
}

func TestConsumeMoreThanLeft(t *testing.T) {
	c, _ := serve(t)
	ctx := context.Background()
	eggs, err := c.Create(ctx, larder.NewItem{Name: "Eggs", Quantity: 6, Unit: larder.UnitPiece})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Consume(ctx, eggs.ID, 10)
	wantProblem(t, err, http.StatusBadRequest, problemInvalid)
	var p *larder.Problem
	if !errors.As(err, &p) || !strings.Contains(p.Detail, "6") {
		t.Fatalf("detail: %v", err)
	}
	if got, err := c.Get(ctx, eggs.ID); err != nil || got.Quantity != 6 {
		t.Fatalf("Get: %+v, %v", got, err)
	}
	left, err := c.Consume(ctx, eggs.ID, 6)
	if err != nil || left.Quantity != 0 {
		t.Fatalf("Consume: %+v, %v", left, err)
	}
	if got, err := c.Get(ctx, eggs.ID); err != nil || got.Quantity != 0 {
		t.Fatalf("Get: %+v, %v", got, err)
	}
}
