package main

import (
	"fmt"
	"os"

	ingestcmd "github.com/Johncode248/Movie-Personalizer/project/service/cmd/ingest"
)

func main() {
	if err := ingestcmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "ingest:", err)
		os.Exit(1)
	}
}
