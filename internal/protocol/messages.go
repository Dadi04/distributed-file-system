package protocol

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const (
	ErrBadRequest    = 400 // 400 Неисправан захтев или недозвољена путања
	ErrNotFound      = 404 // 404 Путања или блок не постоји
	ErrConflict      = 409 // 409 Захтев није у складу са стањем: путања већ постоји, директоријум није празан, очекивана је датотека а не директоријум или обрнуто
	ErrGone          = 410 // 410 Кључ није важећи или је право приступа истекло
	ErrUnprocessable = 422 // 422 Садржај блока не одговара SHA-256 вредности
	ErrInternal      = 500 // 500 Интерна грешка
	ErrUnavailable   = 503 // 503 Нема довољно исправних подсервера
)

type ProtocolError struct {
	Code    int
	Message string
}

func (e *ProtocolError) Error() string {
	return fmt.Sprintf("ERR %d: %s", e.Code, e.Message)
}

type Response struct {
	Kind   string   // "OK", "WAIT", "ERR"
	Args   []string // additional fields for "OK"
	Code   int      // number code for "ERR"
	ErrMsg string   // error description for "ERR"
}

func (r Response) ToError() error {
	if r.Kind != "ERR" {
		return nil
	}
	return &ProtocolError{Code: r.Code, Message: r.ErrMsg}
}

func SplitFields(line string) ([]string, error) {
	if line == "" {
		return nil, errors.New("empty line")
	}
	if strings.ContainsAny(line, "\t\r\n") {
		return nil, errors.New("invalid characters in line")
	}
	fields := strings.Split(line, " ")
	if slices.Contains(fields, "") {
		return nil, errors.New("fields must be separated by exactly one space")
	}
	return fields, nil
}

func FormatOK(args ...string) string {
	if len(args) == 0 {
		return "OK"
	}
	return "OK " + strings.Join(args, " ")
}

func FormatERR(code int, msg string) string {
	msg = strings.ReplaceAll(msg, "\r", " ")
	msg = strings.ReplaceAll(msg, "\n", " ")
	msg = strings.TrimSpace(msg)
	if msg == "" {
		msg = "error"
	}
	return fmt.Sprintf("ERR %d %s", code, msg)
}

func ParseResponse(line string) (Response, error) {
	if line == "" || strings.ContainsAny(line, "\r\n") {
		return Response{}, errors.New("empty response")
	}
	if line == "WAIT" {
		return Response{Kind: "WAIT"}, nil
	}
	if line == "OK" {
		return Response{Kind: "OK"}, nil
	}
	if strings.HasPrefix(line, "OK ") {
		fields, err := SplitFields(line[3:])
		if err != nil {
			return Response{}, fmt.Errorf("invalid OK response: %w", err)
		}
		return Response{Kind: "OK", Args: fields}, nil
	}
	if strings.HasPrefix(line, "ERR ") {
		parts := strings.SplitN(line, " ", 3)
		if len(parts) != 3 || parts[1] == "" || parts[2] == "" {
			return Response{}, errors.New("invalid ERR formatting")
		}
		code, err := strconv.Atoi(parts[1])
		if err != nil || code < 100 || code > 599 {
			return Response{}, errors.New("invalid ERR code error")
		}
		return Response{Kind: "ERR", Code: code, ErrMsg: parts[2]}, nil
	}
	return Response{}, fmt.Errorf("unknown response line: %s", line)
}
