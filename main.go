package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	out := make(chan string, 1)
	go func() {
		defer f.Close()
		defer close(out)

		var buffer string

		for {
			data := make([]byte, 8)
			n, err := f.Read(data)
			if n > 0 {
				buffer += string(data[:n])
				lines := strings.Split(buffer, "\n")

				for i := 0; i < len(lines)-1; i++ {
					out <- lines[i]
				}
				buffer = lines[len(lines)-1]
			}
			if err != nil {
				break
			}
		}
		if buffer != "" {
			out <- buffer
		}
	}()
	return out
}

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal("error", "error", err)
	}

	defer listener.Close()
	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		if conn != nil {
			fmt.Printf("accepted connection from %s\n", conn.RemoteAddr().String())
		}

		go func(c net.Conn) {
			defer c.Close()
			fmt.Printf("handling connection from %s\n", c.RemoteAddr().String())
			for line := range getLinesChannel(c) {
				fmt.Printf("[%s]: %s\n", c.RemoteAddr().String(), line)
			}
			fmt.Printf("done handling connection from %s\n", c.RemoteAddr().String())
		}(conn)

		fmt.Printf("closed connection from %s\n", conn.RemoteAddr().String())
	}
}
