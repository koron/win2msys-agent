package main

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/koron-go/msys2sock"
)

var debugDump = false

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	err := run(ctx)
	if err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	ln, err := msys2sock.Listen("win2msys.sock")
	if err != nil {
		return err
	}
	go func() {
		<-ctx.Done()
		ln.Close()
	}()
	for {
		if err := ctx.Err(); err != nil {
			if errors.Is(err, context.Canceled) {
				return nil
			}
			return err
		}
		conn, err := ln.Accept()
		if err != nil {
			return err
		}
		go func() {
			err := relay(ctx, conn)
			if err != nil {
				log.Printf("relay failed: %s", err)
			}
		}()
	}
}

func readPacket(r io.Reader) ([]byte, error) {
	var h [4]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(h[:])
	if n > 256*1024 {
		return nil, fmt.Errorf("packet is too large: %d", n)
	}
	p := make([]byte, 4+n)
	copy(p[:4], h[:])
	if _, err := io.ReadFull(r, p[4:]); err != nil {
		return nil, err
	}
	return p, nil
}

func relay(ctx context.Context, conn net.Conn) error {
	defer conn.Close()
	var creds = getCreds(conn)
	f, err := openNamedPipe(`\\.\pipe\openssh-ssh-agent`)
	if err != nil {
		return err
	}
	defer f.Close()

	for {
		req, err := readPacket(conn)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return err
		}
		_, err = f.Write(req)
		if err != nil {
			return err
		}
		if debugDump {
			log.Printf("%+v: client -> agent: %x\n", creds, req)
		}

		resp, err := readPacket(f)
		if err != nil {
			return err
		}
		_, err = conn.Write(resp)
		if err != nil {
			return err
		}
		if debugDump {
			log.Printf("%+v: client <- agent: %x\n", creds, resp)
		}
	}
	return nil
}

func getCreds(conn net.Conn) msys2sock.Creds {
	c, ok := conn.(*msys2sock.Conn)
	if !ok {
		return msys2sock.Creds{}
	}
	return c.ClientCreds()
}

func openNamedPipe(name string) (*os.File, error) {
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
