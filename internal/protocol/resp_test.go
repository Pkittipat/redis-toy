package protocol

import (
	"bufio"
	"strings"
	"testing"
)

func TestReadArrayParsesBulkStrings(t *testing.T) {
	input := "*3\r\n$3\r\nSET\r\n$4\r\nname\r\n$9\r\nredis-toy\r\n"
	reader := bufio.NewReader(strings.NewReader(input))

	values, err := ReadArray(reader)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	want := []string{"SET", "name", "redis-toy"}
	if len(values) != len(want) {
		t.Fatalf("expected %d values, got %d", len(want), len(values))
	}
	for i := range want {
		if values[i] != want[i] {
			t.Fatalf("value %d: expected %q, got %q", i, want[i], values[i])
		}
	}
}

func TestReadArrayRejectsNonArray(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("+PING\r\n"))

	_, err := ReadArray(reader)
	if err == nil {
		t.Fatal("expected error for non-array input")
	}
}

func TestEncoders(t *testing.T) {
	tests := map[string]string{
		"simple": EncodeSimpleString("PONG"),
		"bulk":   EncodeBulkString("redis-toy"),
		"nil":    EncodeNilBulkString(),
		"error":  EncodeError("ERR unknown command"),
	}

	if tests["simple"] != "+PONG\r\n" {
		t.Fatalf("unexpected simple string: %q", tests["simple"])
	}
	if tests["bulk"] != "$9\r\nredis-toy\r\n" {
		t.Fatalf("unexpected bulk string: %q", tests["bulk"])
	}
	if tests["nil"] != "$-1\r\n" {
		t.Fatalf("unexpected nil bulk string: %q", tests["nil"])
	}
	if tests["error"] != "-ERR unknown command\r\n" {
		t.Fatalf("unexpected error: %q", tests["error"])
	}
}
