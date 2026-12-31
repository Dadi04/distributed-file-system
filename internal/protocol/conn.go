package protocol

import (
	"bufio"
	"errors"
	"io"
	"net"
	"time"
	"unicode/utf8"
)

const (
	MaxLineLength = 4096

	streamChunkSize = 32 * 1024 // 32KB
)

var ErrLineTooLong = errors.New("line longer than max line length (4096B)")

type Conn struct {
	raw net.Conn
	r   *bufio.Reader
	w   *bufio.Writer
}

func NewConn(raw net.Conn) *Conn {
	return &Conn{
		raw: raw,
		r:   bufio.NewReaderSize(raw, streamChunkSize),
		w:   bufio.NewWriterSize(raw, streamChunkSize),
	}
}

func (c *Conn) Close() error {
	return c.raw.Close()
}

func (c *Conn) RemoteAddr() string {
	if c.raw.RemoteAddr() == nil {
		return ""
	}
	return c.raw.RemoteAddr().String()
}

func (c *Conn) ReadLine(timeout time.Duration) (string, error) {
	err := c.raw.SetReadDeadline(time.Now().Add(timeout))
	if err != nil {
		return "", err
	}

	line, err := c.r.ReadSlice('\n')
	if errors.Is(err, bufio.ErrBufferFull) {
		return "", ErrLineTooLong
	}
	if err != nil {
		return "", err
	}
	if len(line) > MaxLineLength {
		return "", ErrLineTooLong
	}

	line = line[:len(line)-1]
	if !utf8.Valid(line) {
		return "", errors.New("line is not valid UTF-8")
	}
	return string(line), nil
}

func (c *Conn) WriteLine(line string, timeout time.Duration) error {
	if len(line)+1 > MaxLineLength {
		return ErrLineTooLong
	}

	err := c.raw.SetWriteDeadline(time.Now().Add(timeout))
	if err != nil {
		return err
	}

	_, err = c.w.WriteString(line)
	if err != nil {
		return err
	}

	err = c.w.WriteByte('\n')
	if err != nil {
		return err
	}

	return c.w.Flush()
}

func (c *Conn) ReadBytesTo(dst io.Writer, n int64, chunkTimeout time.Duration) error {
	if n < 0 {
		return errors.New("negative block length")
	}
	buf := make([]byte, streamChunkSize)
	remaining := n
	for remaining > 0 {
		toRead := int64(len(buf))
		if remaining < toRead {
			toRead = remaining
		}
		err := c.raw.SetReadDeadline(time.Now().Add(chunkTimeout))
		if err != nil {
			return err
		}
		nr, err := c.r.Read(buf[:toRead])
		if nr > 0 {
			_, werr := dst.Write(buf[:nr])
			if werr != nil {
				return werr
			}
			remaining -= int64(nr)
		}
		if err != nil {
			if errors.Is(err, io.EOF) && remaining == 0 {
				return nil
			}
			return err
		}
	}
	return nil
}

func (c *Conn) WriteBytesFrom(src io.Reader, n int64, chunkTimeout time.Duration) error {
	if n < 0 {
		return errors.New("negative block length")
	}
	buf := make([]byte, streamChunkSize)
	remaining := n
	for remaining > 0 {
		toRead := int64(len(buf))
		if remaining < toRead {
			toRead = remaining
		}
		nr, rerr := src.Read(buf[:toRead])
		if nr > 0 {
			err := c.raw.SetWriteDeadline(time.Now().Add(chunkTimeout))
			if err != nil {
				return err
			}
			_, werr := c.w.Write(buf[:nr])
			if werr != nil {
				return werr
			}
			remaining -= int64(nr)
		}
		if rerr != nil {
			if errors.Is(rerr, io.EOF) && remaining == 0 {
				break
			}
			return rerr
		}
	}
	err := c.raw.SetWriteDeadline(time.Now().Add(chunkTimeout))
	if err != nil {
		return err
	}
	return c.w.Flush()
}
