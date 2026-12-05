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
	"path/filepath"
	"time"

	"github.com/koron-go/msys2sock"
	"github.com/koron/win2msys-agent/internal/namedpipe"
)

const winAgentPipe = `\\.\pipe\openssh-ssh-agent`

var (
	debugLog   = false
	socketName = filepath.Join(homeDir(), ".ssh", "agent", "win2msys-agent.sock")
)

func homeDir() string {
	d, err := os.UserHomeDir()
	if err != nil {
		panic(err.Error())
	}
	return d
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	err := run(ctx)
	if err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	if debugLog {
		log.Printf("socketName=%s", socketName)
	}
	if err := os.MkdirAll(filepath.Dir(socketName), 0700); err != nil {
		return err
	}

	ln, err := msys2sock.Listen(socketName)
	if err != nil {
		if !os.IsExist(err) {
			return err
		}
		// Check and remove staled socket, and retry.
		conn, err := msys2sock.DialTimeout(socketName, 3*time.Second)
		if err == nil {
			conn.Close()
			return fmt.Errorf("another win2msys-agent might already be running on %s", socketName)
		}
		err = os.Remove(socketName)
		if err != nil {
			return err
		}
		ln, err = msys2sock.Listen(socketName)
		if err != nil {
			return err
		}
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
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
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
	var creds = msys2sock.PeerCreds(conn)
	f, err := namedpipe.Open(winAgentPipe)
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
		if debugLog {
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
		if debugLog {
			log.Printf("%+v: client <- agent: %x\n", creds, resp)
		}
	}
	return nil
}
