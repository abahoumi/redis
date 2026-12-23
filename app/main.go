package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
)

func main() {
	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}
	defer l.Close()

	store := NewStore()
	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		go handleConnection(conn, store)
	}
}

func handleConnection(conn net.Conn, store *Store) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		args, err := parseRESP(reader)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return
			}

			fmt.Println("Error parsing command: ", err.Error())
			return
		}

		if len(args) == 0 {
			continue
		}

		cmd := strings.ToUpper(args[0])
		switch cmd {
		case "PING":
			_, err = conn.Write([]byte("+PONG\r\n"))
		case "ECHO":
			if len(args) < 2 {
				_, err = conn.Write([]byte("-ERR wrong number of arguments for 'echo' command\r\n"))
				continue
			}
			_, err = conn.Write([]byte(encodeBulkString(args[1])))
		case "SET":
			if len(args) < 3 {
				_, err = conn.Write([]byte("-ERR wrong number of arguments for 'SET' command\r\n"))
				continue
			}
			store.Set(args[1], args[2])
			_, err = conn.Write([]byte(encodeSimpleString("OK")))
		case "GET":
			if len(args) < 2 {
				_, err = conn.Write([]byte("-ERR wrong number of arguments for 'GET' command\r\n"))
				continue
			}
			val, ok := store.Get(args[1])
			if !ok {
				_, err = conn.Write([]byte("$-1\r\n"))
			} else {
				_, err = conn.Write([]byte(encodeBulkString(val)))
			}
		default:
			_, err = conn.Write([]byte("-ERR unknown command '" + args[0] + "'\r\n"))
		}

		if err != nil {
			fmt.Println("Error writing to connection: ", err.Error())
			return
		}
	}
}
