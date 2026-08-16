package hdrfold

import (
	"errors"
	"sync"
	"testing"
)

func TestAddFoldsAndKeepsOrder(t *testing.T) {
	h := New()
	if err := h.Add("x-id", "1"); err != nil {
		t.Fatal(err)
	}
	if err := h.Add("X-Id", "2"); err != nil {
		t.Fatal(err)
	}
	if got := h.Get("x-id"); got != "1" {
		t.Fatalf("Get=%q", got)
	}
	vals := h.Values("x-id")
	if len(vals) != 2 || vals[0] != "1" || vals[1] != "2" {
		t.Fatalf("Values=%v", vals)
	}
	names := h.Names()
	if len(names) != 1 || names[0] != "X-Id" {
		t.Fatalf("Names=%v", names)
	}
}

func TestCanonicalRequestID(t *testing.T) {
	h := New()
	if err := h.Add("a-request-id", "v"); err != nil {
		t.Fatal(err)
	}
	names := h.Names()
	if len(names) != 1 || names[0] != "A-Request-Id" {
		t.Fatalf("Names=%v", names)
	}
}

func TestSetOverwrites(t *testing.T) {
	h := New()
	if err := h.Add("x-id", "1"); err != nil {
		t.Fatal(err)
	}
	if err := h.Set("X-Id", "9"); err != nil {
		t.Fatal(err)
	}
	vals := h.Values("x-id")
	if len(vals) != 1 || vals[0] != "9" {
		t.Fatalf("Values=%v", vals)
	}
}

func TestEmptyName(t *testing.T) {
	h := New()
	if err := h.Add("", "1"); !errors.Is(err, ErrEmptyName) {
		t.Fatalf("Add want ErrEmptyName, got %v", err)
	}
	if err := h.Set("", "1"); !errors.Is(err, ErrEmptyName) {
		t.Fatalf("Set want ErrEmptyName, got %v", err)
	}
}

func TestValuesAndNamesCopy(t *testing.T) {
	h := New()
	if err := h.Add("b", "1"); err != nil {
		t.Fatal(err)
	}
	if err := h.Add("a", "2"); err != nil {
		t.Fatal(err)
	}
	vals := h.Values("b")
	vals[0] = "zzz"
	if h.Get("b") != "1" {
		t.Fatal("Values mutated internal")
	}
	names := h.Names()
	if names[0] != "A" || names[1] != "B" {
		t.Fatalf("Names=%v", names)
	}
	names[0] = "zzz"
	again := h.Names()
	if again[0] != "A" {
		t.Fatalf("Names mutated internal, got %v", again)
	}
}

func TestGetMissing(t *testing.T) {
	h := New()
	if h.Get("missing") != "" {
		t.Fatal("missing Get should be empty")
	}
}

func TestConcurrentAdd(t *testing.T) {
	h := New()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := h.Add("x-id", "v"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if len(h.Values("x-id")) != 50 {
		t.Fatalf("got %d values", len(h.Values("x-id")))
	}
}
