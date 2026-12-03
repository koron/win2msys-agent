// Package namedpipe provides named pipe for Windows
package namedpipe

import (
	"fmt"
	"os"
	"syscall"
)

func Open(name string) (*os.File, error) {
	ptr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	h, err := syscall.CreateFile(ptr,
		syscall.GENERIC_READ|syscall.GENERIC_WRITE,
		0,
		nil,
		syscall.OPEN_EXISTING,
		syscall.FILE_ATTRIBUTE_NORMAL,
		0)
	if err != nil {
		return nil, fmt.Errorf("failed to CreateFile: %w", err)
	}
	return os.NewFile(uintptr(h), name), nil
}
