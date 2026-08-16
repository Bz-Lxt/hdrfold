package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Bz-Lxt/hdrfold"
)

func main() {
	h := hdrfold.New()
	for _, arg := range os.Args[1:] {
		name, value, _ := strings.Cut(arg, ":")
		if err := h.Add(name, value); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if len(os.Args) > 1 {
		name, _, _ := strings.Cut(os.Args[1], ":")
		fmt.Println(h.Get(name))
	}
}
