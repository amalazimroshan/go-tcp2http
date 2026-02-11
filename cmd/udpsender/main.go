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
	addr, err := net.ResolveUDPAddr("udp", ":42069")
	if err != nil {
		log.Fatal("error", "error", err)
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		log.Fatal("error", "error", err)
	}
	defer conn.Close()

	fmt.Println("UDP listening on :42069")

	for line := range getLinesChannel(conn) {
		fmt.Printf("read: %s\n", line)
	}
	conn.Close()
	fmt.Printf("Connection closed")
}
