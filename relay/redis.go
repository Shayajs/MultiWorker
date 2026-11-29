package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

type redisValue struct {
	kind   byte
	text   string
	number int64
	items  []redisValue
}

func redisCommand(addr string, args ...string) (redisValue, error) {
	values, err := redisBatch(addr, [][]string{args})
	if err != nil {
		return redisValue{}, err
	}
	if len(values) == 0 {
		return redisValue{}, fmt.Errorf("redis vide")
	}
	return values[0], nil
}

func redisBatch(addr string, commands [][]string) ([]redisValue, error) {
	if len(commands) == 0 {
		return nil, nil
	}
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(8 * time.Second))
	var builder strings.Builder
	for _, args := range commands {
		fmt.Fprintf(&builder, "*%d\r\n", len(args))
		for _, arg := range args {
			fmt.Fprintf(&builder, "$%d\r\n%s\r\n", len(arg), arg)
		}
	}
	if _, err := conn.Write([]byte(builder.String())); err != nil {
		return nil, err
	}
	reader := bufio.NewReader(conn)
	values := make([]redisValue, 0, len(commands))
	for range commands {
		value, err := readRedis(reader)
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, nil
}

func readRedis(reader *bufio.Reader) (redisValue, error) {
	kind, err := reader.ReadByte()
	if err != nil {
		return redisValue{}, err
	}
	switch kind {
	case '+', '-', ':':
		line, err := reader.ReadString('\n')
		if err != nil {
			return redisValue{}, err
		}
		line = strings.TrimRight(line, "\r\n")
		value := redisValue{kind: kind, text: line}
		if kind == ':' {
			value.number, _ = strconv.ParseInt(line, 10, 64)
		}
		if kind == '-' {
			return value, fmt.Errorf("%s", line)
		}
		return value, nil
	case '$':
		line, err := reader.ReadString('\n')
		if err != nil {
			return redisValue{}, err
		}
		size, _ := strconv.Atoi(strings.TrimRight(line, "\r\n"))
		if size < 0 {
			return redisValue{kind: '$'}, nil
		}
		buf := make([]byte, size+2)
		if _, err := io.ReadFull(reader, buf); err != nil {
			return redisValue{}, err
		}
		return redisValue{kind: '$', text: string(buf[:size])}, nil
	case '*':
		line, err := reader.ReadString('\n')
		if err != nil {
			return redisValue{}, err
		}
		count, _ := strconv.Atoi(strings.TrimRight(line, "\r\n"))
		value := redisValue{kind: '*', items: make([]redisValue, 0, count)}
		for i := 0; i < count; i++ {
			item, err := readRedis(reader)
			if err != nil {
				return redisValue{}, err
			}
			value.items = append(value.items, item)
		}
		return value, nil
	default:
		return redisValue{}, fmt.Errorf("réponse redis %q", kind)
	}
}
