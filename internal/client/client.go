package client

import (
	"fmt"
	"net"
	"projekat/internal/protocol"
	"strconv"
	"time"
)

const (
	defaultDialTimeout  = 10 * time.Second
	defaultReadTimeout  = 15 * time.Second
	defaultWriteTimeout = 10 * time.Second
)

type Client struct {
	serverAddr   string
	dialTimeout  time.Duration
	readTimeout  time.Duration
	writeTimeout time.Duration
}

func New(serverAddr string) (*Client, error) {
	if !protocol.IsValidAddress(serverAddr) {
		return nil, fmt.Errorf("invalid server address %s (expected computer:port)", serverAddr)
	}
	return &Client{
		serverAddr:   serverAddr,
		dialTimeout:  defaultDialTimeout,
		readTimeout:  defaultReadTimeout,
		writeTimeout: defaultWriteTimeout,
	}, nil
}

func (c *Client) connectServer() (*protocol.Conn, error) {
	raw, err := net.DialTimeout("tcp", c.serverAddr, c.dialTimeout)
	if err != nil {
		return nil, fmt.Errorf("unable to connect to %s: %w", c.serverAddr, err)
	}
	return protocol.NewConn(raw), nil
}

func (c *Client) readFinalResponse(conn *protocol.Conn) (protocol.Response, error) {
	for {
		line, err := conn.ReadLine(c.readTimeout)
		if err != nil {
			return protocol.Response{}, fmt.Errorf("unable to read response from server: %w", err)
		}
		resp, err := protocol.ParseResponse(line)
		if err != nil {
			return protocol.Response{}, fmt.Errorf("unable to parse response from server: %w", err)
		}
		if resp.Kind == "WAIT" {
			continue
		}
		if resp.Kind == "ERR" {
			return protocol.Response{}, resp.ToError()
		}
		return resp, nil
	}
}

func (c *Client) Mkdir(p string) error {
	if !protocol.IsValidPath(p) {
		return fmt.Errorf("invalid path %s", p)
	}
	conn, err := c.connectServer()
	if err != nil {
		return err
	}
	defer conn.Close()

	err = conn.WriteLine("MKDIR "+p, c.writeTimeout)
	if err != nil {
		return err
	}
	resp, err := c.readFinalResponse(conn)
	if err != nil {
		return err
	}
	if len(resp.Args) != 0 {
		return fmt.Errorf("unexpected OK response on MKDIR: %v", resp.Args)
	}
	return nil
}

func (c *Client) Ls(p string) ([]string, error) {
	if !protocol.IsValidPath(p) {
		return nil, fmt.Errorf("invalid path %s", p)
	}
	conn, err := c.connectServer()
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	err = conn.WriteLine("LS "+p, c.writeTimeout)
	if err != nil {
		return nil, err
	}
	resp, err := c.readFinalResponse(conn)
	if err != nil {
		return nil, err
	}
	if len(resp.Args) != 1 {
		return nil, fmt.Errorf("unexpected OK response on LS: %v", resp.Args)
	}
	count, err := strconv.Atoi(resp.Args[0])
	if err != nil || count < 0 {
		return nil, fmt.Errorf("incorrect number of items in LS resp: %q", resp.Args[0])
	}

	rows := make([]string, 0, count)
	for i := range count {
		row, err := conn.ReadLine(c.readTimeout)
		if err != nil {
			return nil, fmt.Errorf("unable to read item %d: %w", i, err)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func (c *Client) Rm(p string) error {
	if !protocol.IsValidPath(p) {
		return fmt.Errorf("invalid path %s", p)
	}
	conn, err := c.connectServer()
	if err != nil {
		return err
	}
	defer conn.Close()

	err = conn.WriteLine("RM "+p, c.writeTimeout)
	if err != nil {
		return err
	}
	resp, err := c.readFinalResponse(conn)
	if err != nil {
		return err
	}
	if len(resp.Args) != 0 {
		return fmt.Errorf("unexpected OK response on RM: %v", resp.Args)
	}
	return nil
}

func (c *Client) Mv(oldPath, newPath string) error {
	if !protocol.IsValidPath(oldPath) || !protocol.IsValidPath(newPath) {
		return fmt.Errorf("invalid path (%q -> %q)", oldPath, newPath)
	}
	conn, err := c.connectServer()
	if err != nil {
		return err
	}
	defer conn.Close()

	err = conn.WriteLine("MV "+oldPath+" "+newPath, c.writeTimeout)
	if err != nil {
		return err
	}
	resp, err := c.readFinalResponse(conn)
	if err != nil {
		return err
	}
	if len(resp.Args) != 0 {
		return fmt.Errorf("unexpected OK response on MV: %v", resp.Args)
	}
	return nil
}
