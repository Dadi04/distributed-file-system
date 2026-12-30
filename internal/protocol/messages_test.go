package protocol

import (
	"errors"
	"testing"
)

func TestSplitFields(t *testing.T) {
	valid := []struct {
		line string
		want int
	}{
		{"PING", 1},
		{"MKDIR /a/b", 2},
		{"ALLOC k31 5 -", 4},
	}
	for _, tc := range valid {
		got, err := SplitFields(tc.line)
		if err != nil {
			t.Errorf("SplitFields(%q) = %v", tc.line, err)
		}
		if len(got) != tc.want {
			t.Errorf("SplitFields(%q) = got %d, want %d", tc.line, len(got), tc.want)
		}
	}

	invalid := []string{
		"",           // empty
		" ",          // empty with whitespace
		" MKDIR /a",  // whitespace at the beginning
		"MKDIR /a ",  // whitespace at the end
		"MKDIR  /a",  // double whitespace
		"MKDIR\t/a",  // tab
		"MKDIR /a\n", // newline
	}
	for _, line := range invalid {
		_, err := SplitFields(line)
		if err == nil {
			t.Errorf("SplitFields(%q) = got nil, want error", line)
		}
	}
}

func TestFormatOKAndERR(t *testing.T) {
	got := FormatOK()
	if got != "OK" {
		t.Errorf("FormatOK() = got %q, want OK", got)
	}
	got = FormatOK("k31", "30", "1048576")
	if got != "OK k31 30 1048576" {
		t.Errorf("FormatOK(...) = got %q, want OK k31", got)
	}
	got = FormatERR(ErrNotFound, "file doesnt exist\nnew line")
	if got != "ERR 404 file doesnt exist new line" {
		t.Errorf("FormatERR(...) = %q", got)
	}
}

func TestParseResponse(t *testing.T) {
	resp, err := ParseResponse("WAIT")
	if err != nil || resp.Kind != "WAIT" {
		t.Fatalf("ParseResponse(WAIT) = (%+v, %v)", resp, err)
	}

	resp, err = ParseResponse("OK k31 30 1048576")
	if err != nil || resp.Kind != "OK" || len(resp.Args) != 3 || resp.Args[0] != "k31" {
		t.Fatalf("ParseResponse(OK ...) = (%+v, %v)", resp, err)
	}

	resp, err = ParseResponse("ERR 404 path doesnt exist")
	if err != nil || resp.Kind != "ERR" || resp.Code != ErrNotFound || resp.ErrMsg != "path doesnt exist" {
		t.Fatalf("ParseResponse(ERR ...) = (%+v, %v)", resp, err)
	}
	var protocolErr *ProtocolError
	if !errors.As(resp.ToError(), &protocolErr) || protocolErr.Code != ErrNotFound {
		t.Fatalf("ToError() did not return *ProtocolError with code 404)")
	}

	invalid := []string{
		"",                // empty
		"HTTP/1.1 200 OK", // invalid name
		"OK  k31",         // double whitespace
		"ERR 404",         // no error msg
		"ERR abc opis",    // no error code
		"WAIT extra",      // wait has arguments
	}
	for _, line := range invalid {
		_, err := ParseResponse(line)
		if err == nil {
			t.Errorf("ParseResponse(%q) = got nil, want error", line)
		}
	}
}
