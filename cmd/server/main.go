package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"projekat/internal/server"
	"syscall"
)

func main() {
	cfg, err := server.ParseConfig(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "argument parse error: %v\n", err)
		os.Exit(1)
	}

	server, err := server.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "server initialization error: %v\n", err)
		os.Exit(1)
	}
	defer server.Close()

	err = server.Listen("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "server starting error: %v\n", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err = server.Serve(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "server startup error: %v\n", err)
		os.Exit(1)
	}
}
