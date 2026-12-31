package protocol

import (
	"bytes"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

func TestConnReadWriteLines(t *testing.T) {
	c1, c2 := net.Pipe()
	client := NewConn(c1)
	server := NewConn(c2)
	defer client.Close()
	defer server.Close()

	go func() {
		_ = client.WriteLine("MKDIR /dir1", time.Second)
		_ = client.WriteLine("LS /", time.Second)
	}()

	line1, err := server.ReadLine(time.Second)
	if err != nil || line1 != "MKDIR /dir1" {
		t.Fatalf("line1 = (%q, %v), want %q", line1, err, "MKDIR /dir1")
	}

	line2, err := server.ReadLine(time.Second)
	if err != nil || line2 != "LS /" {
		t.Fatalf("line2 = (%q, %v), want %q", line2, err, "LS /")
	}
}

func TestConnLineTooLong(t *testing.T) {
	c1, c2 := net.Pipe()
	server := NewConn(c2)
	defer c1.Close()
	defer server.Close()

	go func() {
		_, _ = c1.Write([]byte(strings.Repeat("a", MaxLineLength) + "\n"))
	}()

	_, err := server.ReadLine(time.Second)
	if !errors.Is(err, ErrLineTooLong) {
		t.Fatalf("ReadLine err = %v, want ErrLineTooLong", err)
	}
}

func TestConnHeaderAndBinaryDataNoByteLoss(t *testing.T) {
	c1, c2 := net.Pipe()
	server := NewConn(c2)
	defer c1.Close()
	defer server.Close()

	data := []byte{'h', 'e', '\n', 'l', 'o'}
	go func() {
		var packet bytes.Buffer
		packet.WriteString("WRITE b17 5 2cf24dba\n")
		packet.Write(data)
		packet.WriteString("PING\n")
		_, _ = c1.Write(packet.Bytes())
	}()

	header, err := server.ReadLine(time.Second)
	if err != nil || header != "WRITE b17 5 2cf24dba" {
		t.Fatalf("header = (%q, %v), want %q", header, err, "WRITE b17 5 2cf24dba")
	}

	var got bytes.Buffer
	err = server.ReadBytesTo(&got, 5, time.Second)
	if err != nil {
		t.Fatalf("ReadBytesTo err = %v", err)
	}
	if !bytes.Equal(got.Bytes(), data) {
		t.Fatalf("data = %q, want %q", got.Bytes(), data)
	}

	next, err := server.ReadLine(time.Second)
	if err != nil || next != "PING" {
		t.Fatalf("next = (%q, %v), want %q", next, err, "PING")
	}
}

func TestConnReadTimeout(t *testing.T) {
	c1, c2 := net.Pipe()
	server := NewConn(c2)
	defer c1.Close()
	defer server.Close()

	_, err := server.ReadLine(50 * time.Millisecond)
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
	var netErr net.Error
	if !errors.As(err, &netErr) || !netErr.Timeout() {
		t.Fatalf("expected net.Error timeout, got %v", err)
	}
}
