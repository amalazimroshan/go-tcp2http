package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main(){
	f, err := os.Open("messages.txt")
	if err != nil{
		log.Fatal("error", "error", err)
	}
	defer f.Close()

	var buffer string

	for{
		data := make([]byte, 8)
		n, err := f.Read(data)
		if n > 0{
			buffer += string(data[:n])
			lines := strings.Split(buffer, "\n")

			for i:=0; i<len(lines)-1; i++ {
				fmt.Printf("read: %s\n", lines[i])
			}
			buffer = lines[len(lines)-1]
		}
		if err != nil{
			break
		}
	}
		if buffer != ""{
			fmt.Printf("read: %s\n", buffer)
		}
}