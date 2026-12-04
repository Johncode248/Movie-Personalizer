package main

import (
	"fmt"
	"os"

	"github.com/Johncode248/Movie-Personalizer/project/service/cmd/worker"
)

func main() {
	if err := worker.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "worker:", err)
		os.Exit(1)
	}
}
