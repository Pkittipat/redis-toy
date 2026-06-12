package protocol

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func ReadArray(reader *bufio.Reader) ([]string, error) {
	line, err := readLine(reader)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(line, "*") {
		return nil, fmt.Errorf("expected array, got %q", line)
	}

	count, err := strconv.Atoi(strings.TrimPrefix(line, "*"))
	if err != nil {
		return nil, fmt.Errorf("invalid array length: %w", err)
	}
	if count < 0 {
		return nil, fmt.Errorf("negative array length is not supported")
	}

	values := make([]string, 0, count)
	for i := 0; i < count; i++ {
		header, err := readLine(reader)
		if err != nil {
			return nil, err
		}
		if !strings.HasPrefix(header, "$") {
			return nil, fmt.Errorf("expected bulk string, got %q", header)
		}

		length, err := strconv.Atoi(strings.TrimPrefix(header, "$"))
		if err != nil {
			return nil, fmt.Errorf("invalid bulk string length: %w", err)
		}
		if length < 0 {
			return nil, fmt.Errorf("null bulk strings are not supported in commands")
		}

		buf := make([]byte, length+2)
		if _, err := io.ReadFull(reader, buf); err != nil {
			return nil, err
		}
		if string(buf[length:]) != "\r\n" {
			return nil, fmt.Errorf("bulk string missing CRLF terminator")
		}

		values = append(values, string(buf[:length]))
	}

	return values, nil
}

func EncodeSimpleString(value string) string {
	return "+" + value + "\r\n"
}

func EncodeBulkString(value string) string {
	return fmt.Sprintf("$%d\r\n%s\r\n", len(value), value)
}

func EncodeNilBulkString() string {
	return "$-1\r\n"
}

func EncodeError(message string) string {
	return "-" + message + "\r\n"
}

func readLine(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	if !strings.HasSuffix(line, "\r\n") {
		return "", fmt.Errorf("line missing CRLF terminator")
	}
	return strings.TrimSuffix(line, "\r\n"), nil
}
