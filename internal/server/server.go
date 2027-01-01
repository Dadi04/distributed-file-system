package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"projekat/internal/protocol"
	"strconv"
	"sync"
	"time"
)

const (
	connReadTimeout  = 60 * time.Second
	connWriteTimeout = 15 * time.Second
)

type Server struct {
	cfg      Config
	meta     *MetadataStore
	logger   *log.Logger
	logFile  *os.File
	listener net.Listener
	wg       sync.WaitGroup
}

func New(cfg Config) (*Server, error) {
	err := os.MkdirAll(cfg.DataDir, 0o755)
	if err != nil {
		return nil, fmt.Errorf("unable to create directory %q: %w", cfg.DataDir, err)
	}

	logPath := filepath.Join(cfg.DataDir, "server.log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("unable to open log file %q: %w", logPath, err)
	}

	logger := log.New(io.MultiWriter(os.Stdout, logFile), "[CS] ", log.LstdFlags|log.Lmicroseconds)

	return &Server{
		cfg:     cfg,
		meta:    NewMetadataStore(),
		logger:  logger,
		logFile: logFile,
	}, nil
}

func (s *Server) Listen(addr string) error {
	if addr == "" {
		addr = fmt.Sprintf(":%d", s.cfg.Port)
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed listening to %s: %w", addr, err)
	}
	s.listener = listener
	s.logger.Printf("central server listening on %s (dir=%s, R=%d, B=%d)", listener.Addr(), s.cfg.DataDir, s.cfg.R, s.cfg.B)
	return nil
}

func (s *Server) Addr() string {
	if s.listener == nil {
		return ""
	}
	return s.listener.Addr().String()
}

func (s *Server) Serve(ctx context.Context) error {
	if s.listener == nil {
		return fmt.Errorf("central server did not initiate a listener")
	}

	go func() {
		<-ctx.Done()
		_ = s.listener.Close()
	}()

	for {
		rawConn, err := s.listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				break
			}
			if errors.Is(err, net.ErrClosed) {
				break
			}
			s.logger.Printf("failed to accept connection: %v", err)
			continue
		}

		s.wg.Add(1)
		go func(c net.Conn) {
			defer s.wg.Done()
			s.handleConn(c)
		}(rawConn)
	}

	s.wg.Wait()
	s.logger.Printf("central server stopped")
	return nil
}

func (s *Server) Close() error {
	var errs []error
	if s.listener != nil {
		err := s.listener.Close()
		if err != nil && !errors.Is(err, net.ErrClosed) {
			errs = append(errs, err)
		}
	}
	if s.logFile != nil {
		err := s.logFile.Close()
		if err != nil && !errors.Is(err, os.ErrClosed) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (s *Server) handleConn(rawConn net.Conn) {
	conn := protocol.NewConn(rawConn)
	defer conn.Close()

	for {
		line, err := conn.ReadLine(connReadTimeout)
		if err != nil {
			if errors.Is(err, protocol.ErrLineTooLong) {
				_ = conn.WriteLine(protocol.FormatERR(protocol.ErrBadRequest, "line is too long"), connWriteTimeout)
				return
			}
			return
		}

		fields, err := protocol.SplitFields(line)
		if err != nil {
			werr := conn.WriteLine(protocol.FormatERR(protocol.ErrBadRequest, "invalid line format"), connWriteTimeout)
			if werr != nil {
				return
			}
			continue
		}

		err = s.dispatch(conn, fields)
		if err != nil {
			return
		}
	}
}

func (s *Server) dispatch(conn *protocol.Conn, fields []string) error {
	command := fields[0]
	switch command {
	case "MKDIR":
		if len(fields) != 2 {
			return conn.WriteLine(protocol.FormatERR(protocol.ErrBadRequest, "expected: MKDIR <path>"), connWriteTimeout)
		}
		err := s.meta.Mkdir(fields[1])
		if err != nil {
			return writeProtocolError(conn, err)
		}
		return conn.WriteLine(protocol.FormatOK(), connWriteTimeout)
	case "LS":
		if len(fields) != 2 {
			return conn.WriteLine(protocol.FormatERR(protocol.ErrBadRequest, "expected: LS <path>"), connWriteTimeout)
		}
		entries, err := s.meta.Ls(fields[1])
		if err != nil {
			return writeProtocolError(conn, err)
		}
		err = conn.WriteLine(protocol.FormatOK(strconv.Itoa(len(entries))), connWriteTimeout)
		if err != nil {
			return err
		}
		for _, e := range entries {
			kind := "F"
			if e.IsDir {
				kind = "D"
			}
			row := fmt.Sprintf("%s %s %d", kind, e.Name, e.Size)
			err = conn.WriteLine(row, connWriteTimeout)
			if err != nil {
				return err
			}
		}
		return nil
	case "RM":
		if len(fields) != 2 {
			return conn.WriteLine(protocol.FormatERR(protocol.ErrBadRequest, "expected: RM <path>"), connWriteTimeout)
		}
		err := s.meta.Rm(fields[1])
		if err != nil {
			return writeProtocolError(conn, err)
		}
		return conn.WriteLine(protocol.FormatOK(), connWriteTimeout)
	case "MV":
		if len(fields) != 3 {
			return conn.WriteLine(protocol.FormatERR(protocol.ErrBadRequest, "expected: MV <old_path> <new_path>"), connWriteTimeout)
		}
		err := s.meta.Mv(fields[1], fields[2])
		if err != nil {
			return writeProtocolError(conn, err)
		}
		return conn.WriteLine(protocol.FormatOK(), connWriteTimeout)
	default:
		return conn.WriteLine(protocol.FormatERR(protocol.ErrBadRequest, "unknown command"), connWriteTimeout)
	}
}

func writeProtocolError(conn *protocol.Conn, err error) error {
	var pe *protocol.ProtocolError
	if errors.As(err, &pe) {
		return conn.WriteLine(protocol.FormatERR(pe.Code, pe.Message), connWriteTimeout)
	}
	return conn.WriteLine(protocol.FormatERR(protocol.ErrInternal, "internal error"), connWriteTimeout)
}
