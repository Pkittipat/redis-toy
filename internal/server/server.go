package server

import (
	"bufio"
	"context"
	"errors"
	"net"
	"strings"
	"sync"

	"github.com/pkittipat/redis-toy/internal/protocol"
	"github.com/pkittipat/redis-toy/internal/storage"
)

type Server struct {
	addr     string
	store    *storage.Memory
	listener net.Listener
	done     chan struct{}
	once     sync.Once
}

func New(addr string, store *storage.Memory) *Server {
	return &Server{
		addr:  addr,
		store: store,
		done:  make(chan struct{}),
	}
}

func (s *Server) ListenAndServe() error {
	listener, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	return s.Serve(listener)
}

func (s *Server) Serve(listener net.Listener) error {
	s.listener = listener
	defer s.closeDone()

	for {
		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-s.done:
				return nil
			default:
				return err
			}
		}

		go s.handleConn(conn)
	}
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.closeDone()
	if s.listener != nil {
		if err := s.listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			return err
		}
	}

	select {
	case <-s.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Server) handleConn(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	for {
		args, err := protocol.ReadArray(reader)
		if err != nil {
			return
		}

		if _, err := conn.Write([]byte(s.handle(args))); err != nil {
			return
		}
	}
}

func (s *Server) handle(args []string) string {
	if len(args) == 0 {
		return protocol.EncodeError("ERR empty command")
	}

	command := strings.ToUpper(args[0])
	switch command {
	case "PING":
		if len(args) != 1 {
			return protocol.EncodeError("ERR wrong number of arguments for 'PING'")
		}
		return protocol.EncodeSimpleString("PONG")
	case "SET":
		if len(args) != 3 {
			return protocol.EncodeError("ERR wrong number of arguments for 'SET'")
		}
		s.store.Set(args[1], args[2])
		return protocol.EncodeSimpleString("OK")
	case "GET":
		if len(args) != 2 {
			return protocol.EncodeError("ERR wrong number of arguments for 'GET'")
		}
		value, ok := s.store.Get(args[1])
		if !ok {
			return protocol.EncodeNilBulkString()
		}
		return protocol.EncodeBulkString(value)
	default:
		return protocol.EncodeError("ERR unknown command '" + args[0] + "'")
	}
}

func (s *Server) closeDone() {
	s.once.Do(func() {
		close(s.done)
	})
}
