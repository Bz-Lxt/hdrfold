package hdrfold_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Bz-Lxt/hdrfold"
)

func TestOversizedNameMatchesSentinel(t *testing.T) {
	h := hdrfold.New()
	ok := strings.Repeat("n", 64)
	if err := h.Set(ok, "1"); err != nil {
		t.Fatalf("64-byte name should be accepted: %v", err)
	}
	long := strings.Repeat("n", 65)
	if err := h.Set(long, "1"); !errors.Is(err, hdrfold.ErrTooLong) {
		t.Fatalf("Set want ErrTooLong, got %v", err)
	}
	if err := h.Add(long, "2"); !errors.Is(err, hdrfold.ErrTooLong) {
		t.Fatalf("Add want ErrTooLong, got %v", err)
	}
	for _, name := range h.Names() {
		if len(name) > 64 {
			t.Fatalf("oversized name leaked into store: %q", name)
		}
	}
}
