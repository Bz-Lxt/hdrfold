package hdrfold_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/Bz-Lxt/hdrfold"
)

func TestParallelSameFieldKeepsEveryValue(t *testing.T) {
	h := hdrfold.New()
	const n = 200
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		i := i
		go func() {
			defer wg.Done()
			<-start
			if err := h.AddMany("Z-Id", fmt.Sprintf("v%d", i)); err != nil {
				t.Error(err)
			}
		}()
	}
	close(start)
	wg.Wait()
	if got := len(h.Values("Z-Id")); got != n {
		t.Fatalf("got %d values, want %d", got, n)
	}
}
