package main

import (
	"fmt"
	"io"
	"log"
	"os"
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
	f, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal("error", "error", err)
	}

	lines := getLinesChannel(f)
	for line := range lines {
		fmt.Printf("read: %s\n", line)
	}
}
