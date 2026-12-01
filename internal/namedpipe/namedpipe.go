//go:build !windows

package namedpipe

import (
	"errors"
	"os"
)

func Open(name string) (*os.File, error) {
	return nil, errors.New("namedpipe: not supported on this platform")
}
