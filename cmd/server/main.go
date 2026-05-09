package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
)

func main() {
	srv := NewServer()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	if err := srv.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error shutting down server: %v\n", err)
		os.Exit(1)
	}
}
