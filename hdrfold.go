package hdrfold

import (
	"errors"
	"sort"
	"strings"
	"sync"
	"unicode"
)

var ErrEmptyName = errors.New("hdrfold: empty name")

// Header folds HTTP-style names and stores multi-values in insert order.
type Header struct {
	mu   sync.Mutex
	vals map[string][]string
}

func New() *Header {
	return &Header{vals: make(map[string][]string)}
}

func canonical(name string) (string, error) {
	if name == "" {
		return "", ErrEmptyName
	}
	parts := strings.Split(name, "-")
	for i, part := range parts {
		if part == "" {
			continue
		}
		runes := []rune(strings.ToLower(part))
		runes[0] = unicode.ToUpper(runes[0])
		parts[i] = string(runes)
	}
	return strings.Join(parts, "-"), nil
}

func (h *Header) Set(name, value string) error {
	canon, err := canonical(name)
	if err != nil {
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.vals[canon] = []string{value}
	return nil
}

func (h *Header) Add(name, value string) error {
	canon, err := canonical(name)
	if err != nil {
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.vals[canon] = append(h.vals[canon], value)
	return nil
}

func (h *Header) Get(name string) string {
	canon, err := canonical(name)
	if err != nil {
		return ""
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	vs := h.vals[canon]
	if len(vs) == 0 {
		return ""
	}
	return vs[0]
}

func (h *Header) Values(name string) []string {
	canon, err := canonical(name)
	if err != nil {
		return []string{}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	src := h.vals[canon]
	out := make([]string, len(src))
	copy(out, src)
	return out
}

func (h *Header) Names() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]string, 0, len(h.vals))
	for name := range h.vals {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func (h *Header) Merge(other *Header) {
	if other == nil {
		h.mu.Lock()
		h.vals = make(map[string][]string)
		h.mu.Unlock()
		return
	}
	other.mu.Lock()
	copied := make(map[string][]string, len(other.vals))
	for name, vs := range other.vals {
		item := make([]string, len(vs))
		copy(item, vs)
		copied[name] = item
	}
	other.mu.Unlock()
	for name, vs := range copied {
		for _, v := range vs {
			_ = h.Add(name, v)
		}
	}
}
