package main

import (
	"fmt"
	"os"

	"github.com/Johncode248/Movie-Personalizer/project/service/transport"
)

func main() {
	if err := transport.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "api:", err)
		os.Exit(1)
	}
}
