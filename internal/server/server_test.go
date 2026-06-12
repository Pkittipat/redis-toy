package server

import (
	"bufio"
	"context"
	"io"
	"net"
	"testing"
	"time"

	"github.com/pkittipat/redis-toy/internal/storage"
)

func TestServerHandlesPingSetGet(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	srv := New(listener.Addr().String(), storage.NewMemory())
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(listener)
	}()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			t.Fatalf("shutdown: %v", err)
		}
	})

	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)
	writeAndRead(t, conn, reader, "*1\r\n$4\r\nPING\r\n", "+PONG\r\n")
	writeAndRead(t, conn, reader, "*3\r\n$3\r\nSET\r\n$4\r\nname\r\n$9\r\nredis-toy\r\n", "+OK\r\n")
	writeAndRead(t, conn, reader, "*2\r\n$3\r\nGET\r\n$4\r\nname\r\n", "$9\r\nredis-toy\r\n")
	writeAndRead(t, conn, reader, "*2\r\n$3\r\nGET\r\n$7\r\nmissing\r\n", "$-1\r\n")

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("serve returned early: %v", err)
		}
	default:
	}
}

func TestServerReturnsErrorsForInvalidCommands(t *testing.T) {
	srv := New("127.0.0.1:0", storage.NewMemory())

	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "unknown", args: []string{"NOPE"}, want: "-ERR unknown command 'NOPE'\r\n"},
		{name: "set arity", args: []string{"SET", "only-key"}, want: "-ERR wrong number of arguments for 'SET'\r\n"},
		{name: "get arity", args: []string{"GET"}, want: "-ERR wrong number of arguments for 'GET'\r\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := srv.handle(tt.args)
			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func writeAndRead(t *testing.T, conn net.Conn, reader *bufio.Reader, request, want string) {
	t.Helper()

	if _, err := conn.Write([]byte(request)); err != nil {
		t.Fatalf("write: %v", err)
	}

	got := make([]byte, len(want))
	if _, err := io.ReadFull(reader, got); err != nil {
		t.Fatalf("read: %v", err)
	}

	if string(got) != want {
		t.Fatalf("expected %q, got %q", want, string(got))
	}
}
