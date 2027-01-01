package client

import (
	"context"
	"errors"
	"net"
	"projekat/internal/protocol"
	"projekat/internal/server"
	"testing"
)

func TestClientDirectoryOperations(t *testing.T) {
	cfg := server.Config{
		Port: 0, DataDir: t.TempDir(),
		R: 2, B: 1024, T: 10, X: 5, M: 10, K: 3, N: 2, C: 10,
	}
	server, err := server.New(cfg)
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer server.Close()

	err = server.Listen("127.0.0.1:0")
	if err != nil {
		t.Fatalf("server.Listen: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- server.Serve(ctx)
	}()
	defer func() {
		cancel()
		<-done
	}()

	c, err := New(server.Addr())
	if err != nil {
		t.Fatalf("client.New: %v", err)
	}

	err = c.Mkdir("/projects")
	if err != nil {
		t.Fatalf("Mkdir: %v", err)
	}

	rows, err := c.Ls("/")
	if err != nil || len(rows) != 1 || rows[0] != "D projects 0" {
		t.Fatalf("Ls(/) = (%v, %v), want [D projects 0]", rows, err)
	}

	err = c.Mv("/projects", "/work")
	if err != nil {
		t.Fatalf("Mv: %v", err)
	}

	err = c.Rm("/work")
	if err != nil {
		t.Fatalf("Rm: %v", err)
	}

	err = c.Rm("/work")
	var pe *protocol.ProtocolError
	if !errors.As(err, &pe) || pe.Code != protocol.ErrNotFound {
		t.Fatalf("Rm missing err = %v, want 404", err)
	}
}

func TestClientRejectNonProtocolHTTPServer(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	defer listener.Close()

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		buf := make([]byte, 256)
		_, _ = conn.Read(buf)
		_, _ = conn.Write([]byte("HTTP/1.1 400 Bad Request\r\nContent-Length: 0\r\n\r\n"))
	}()

	c, err := New(listener.Addr().String())
	if err != nil {
		t.Fatalf("Client.New: %v", err)
	}
	_, err = c.Ls("/")
	if err == nil {
		t.Fatal("expected protocol error when talking to HTTP server, got nil")
	}
}
