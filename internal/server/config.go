package server

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// server <port> <direktorijum> <R> <B> <t> <x> <m> <k> <n> <c>
type Config struct {
	Port    int
	DataDir string
	R       int   // number of copies of each block
	B       int64 // max block size in bytes
	T       int   // duration of access rights in seconds
	X       int   // subserver availability timeout in seconds
	M       int   // maximum COPY/DELETE command processing time in seconds
	K       int   // number of failed COPY/DELETE commands to declare failure
	N       int   // number of COPY/DELETE worker goroutines
	C       int   // command buffer capacity
}

func ParseConfig(args []string) (Config, error) {
	if len(args) != 10 {
		return Config{}, fmt.Errorf("10 arguments expected (<port> <directory> <R> <B> <t> <x> <m> <k> <n> <c>), got %d", len(args))
	}

	port, err := strconv.Atoi(args[0])
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("port must be between 1 and 65535, got %d", port)
	}

	dataDir := strings.TrimSpace(args[1])
	if dataDir == "" {
		return Config{}, errors.New("dataDir must not be blank")
	}

	r, err := parsePositiveInt("R", args[2])
	if err != nil {
		return Config{}, err
	}

	b, err := parsePositiveInt64("B", args[3])
	if err != nil {
		return Config{}, err
	}

	tSec, err := parsePositiveInt("t", args[4])
	if err != nil {
		return Config{}, err
	}

	xSec, err := parsePositiveInt("x", args[5])
	if err != nil {
		return Config{}, err
	}

	mSec, err := parsePositiveInt("m", args[6])
	if err != nil {
		return Config{}, err
	}

	k, err := parsePositiveInt("k", args[7])
	if err != nil {
		return Config{}, err
	}

	n, err := parsePositiveInt("n", args[8])
	if err != nil {
		return Config{}, err
	}

	c, err := parsePositiveInt("c", args[9])
	if err != nil {
		return Config{}, err
	}

	return Config{
		Port:    port,
		DataDir: dataDir,
		R:       r,
		B:       b,
		T:       tSec,
		X:       xSec,
		M:       mSec,
		K:       k,
		N:       n,
		C:       c,
	}, nil
}

func (c Config) LeaseDuration() time.Duration {
	return time.Duration(c.T) * time.Second
}

func (c Config) SubserverTimeout() time.Duration {
	return time.Duration(c.X) * time.Second
}

func (c Config) TaskTimeout() time.Duration {
	return time.Duration(c.M) * time.Second
}

func parsePositiveInt(name, raw string) (int, error) {
	v, err := strconv.Atoi(raw)
	if err != nil || v < 1 {
		return 0, fmt.Errorf("argument %s=%q must be a positive integer", name, raw)
	}
	return v, nil
}

func parsePositiveInt64(name, raw string) (int64, error) {
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v < 1 {
		return 0, fmt.Errorf("argument %s=%q must be a positive integer", name, raw)
	}
	return v, nil
}
