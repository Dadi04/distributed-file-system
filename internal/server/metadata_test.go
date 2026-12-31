package server

import (
	"errors"
	"fmt"
	"projekat/internal/protocol"
	"sync"
	"testing"
)

func assertProtocolCode(t *testing.T, err error, wantCode int) {
	t.Helper()
	var pe *protocol.ProtocolError
	if !errors.As(err, &pe) {
		t.Fatalf("expected *protocol.ProtocolError(%d), got: %v", wantCode, err)
	}
	if pe.Code != wantCode {
		t.Fatalf("error code = %d (%s), want %d", pe.Code, pe.Message, wantCode)
	}
}

func TestMetadataMkdirLsRmMv(t *testing.T) {
	store := NewMetadataStore()

	err := store.Mkdir("/beta")
	if err != nil {
		t.Fatalf("Mkdir /beta: %v", err)
	}
	err = store.Mkdir("/alpha")
	if err != nil {
		t.Fatalf("Mkdir /alpha: %v", err)
	}
	err = store.Mkdir("/alpha/sub")
	if err != nil {
		t.Fatalf("Mkdir /alpha/sub: %v", err)
	}

	entries, err := store.Ls("/")
	if err != nil {
		t.Fatalf("Ls /: %v", err)
	}
	if len(entries) != 2 || entries[0].Name != "alpha" || entries[1].Name != "beta" {
		t.Fatalf("Ls / = %+v, want [alpha, beta]", entries)
	}

	assertProtocolCode(t, store.Rm("/alpha"), protocol.ErrConflict)
	assertProtocolCode(t, store.Mv("/alpha", "/alpha/sub/moved"), protocol.ErrConflict)

	err = store.Mv("/alpha", "/alpha2")
	if err != nil {
		t.Fatalf("Mv /alpha -> /alpha2: %v", err)
	}

	subEntries, err := store.Ls("/alpha2")
	if err != nil || len(subEntries) != 1 || subEntries[0].Name != "sub" {
		t.Fatalf("Ls /alpha2 = (%+v, %v), want [sub]", subEntries, err)
	}

	err = store.Rm("/alpha2/sub")
	if err != nil {
		t.Fatalf("Rm /alpha2/sub: %v", err)
	}
	err = store.Rm("/alpha2")
	if err != nil {
		t.Fatalf("Rm /alpha2: %v", err)
	}
}

func TestMetadataErrorCodes(t *testing.T) {
	store := NewMetadataStore()

	assertProtocolCode(t, store.Mkdir("bad/path"), protocol.ErrBadRequest)
	assertProtocolCode(t, store.Mkdir("/"), protocol.ErrConflict)
	assertProtocolCode(t, store.Mkdir("/doesnt_exist/sub"), protocol.ErrNotFound)
	_, err := store.Ls("/doesnt_exist")
	assertProtocolCode(t, err, protocol.ErrNotFound)
	assertProtocolCode(t, store.Rm("/"), protocol.ErrConflict)
	assertProtocolCode(t, store.Rm("/doesnt_exist"), protocol.ErrNotFound)
	assertProtocolCode(t, store.Mv("/doesnt_exist", "/new"), protocol.ErrNotFound)
}

func TestMetadataConcurrentAccess(t *testing.T) {
	store := NewMetadataStore()
	var wg sync.WaitGroup

	for i := range 20 {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()
			dir := fmt.Sprintf("/dir%d", id)
			err := store.Mkdir(dir)
			if err != nil {
				t.Errorf("Mkdir %s: %v", dir, err)
			}
			_, err = store.Ls("/")
			if err != nil {
				t.Errorf("Ls /: %v", err)
			}
		}(i)
	}
	wg.Wait()

	entries, err := store.Ls("/")
	if err != nil || len(entries) != 20 {
		t.Fatalf("Ls / after concurrent Mkdir: len=%d, err=%v", len(entries), err)
	}
}
