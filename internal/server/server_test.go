package server

import (
	"context"
	"net"
	"projekat/internal/protocol"
	"strings"
	"testing"
	"time"
)

func TestServerBasicDirectoryCommandsOverTCP(t *testing.T) {
	cfg := Config{
		Port:    0,
		DataDir: t.TempDir(),
		R:       2,
		B:       1024,
		T:       10,
		X:       5,
		M:       10,
		K:       3,
		N:       2,
		C:       10,
	}

	server, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer server.Close()

	err = server.Listen("127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- server.Serve(ctx)
	}()

	raw, err := net.DialTimeout("tcp", server.Addr(), time.Second)
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	conn := protocol.NewConn(raw)

	err = conn.WriteLine("MKDIR /docs", time.Second)
	if err != nil {
		t.Fatalf("WriteLine MKDIR: %v", err)
	}
	line, err := conn.ReadLine(time.Second)
	if err != nil || line != "OK" {
		t.Fatalf("MKDIR resp = (%q, %v), want OK", line, err)
	}

	err = conn.WriteLine("LS /", time.Second)
	if err != nil {
		t.Fatalf("WriteLine LS: %v", err)
	}
	line, err = conn.ReadLine(time.Second)
	if err != nil || line != "OK 1" {
		t.Fatalf("LS header = (%q, %v), want OK 1", line, err)
	}
	row, err := conn.ReadLine(time.Second)
	if err != nil || row != "D docs 0" {
		t.Fatalf("LS row = (%q, %v), want D docs 0", row, err)
	}

	err = conn.WriteLine("RANDOM 123", time.Second)
	if err != nil {
		t.Fatalf("WriteLine bad command: %v", err)
	}
	line, err = conn.ReadLine(time.Second)
	if err != nil || !strings.HasPrefix(line, "ERR 400 ") {
		t.Fatalf("bad command resp = (%q, %v), want ERR 400 ...", line, err)
	}

	err = conn.WriteLine("MV /docs /archive", time.Second)
	if err != nil {
		t.Fatalf("WriteLine MV: %v", err)
	}
	line, err = conn.ReadLine(time.Second)
	if err != nil || line != "OK" {
		t.Fatalf("MV resp = (%q, %v), want OK", line, err)
	}

	err = conn.WriteLine("RM /archive", time.Second)
	if err != nil {
		t.Fatalf("WriteLine RM: %v", err)
	}
	line, err = conn.ReadLine(time.Second)
	if err != nil || line != "OK" {
		t.Fatalf("RM resp = (%q, %v), want OK", line, err)
	}

	_ = conn.Close()
	cancel()
	err = <-done
	if err != nil {
		t.Fatalf("Serve returned error: %v", err)
	}
}
