package main

import (
	"fmt"
	"net"
	"os"
	"time"
)

func main() {
	port := os.Args[1] //pass port as argument eg 8080 or 3000
	go listen(port)

	for {
		time.Sleep(5 * time.Second)
		fmt.Printf("Node %s is healthy at %s\n", port, time.Now().Format(time.Kitchen))
	}
}

func listen(port string) {
	ln, _ := net.Listen("tcp", port)
	fmt.Println("Node listening on", port)
	for {
		conn, _ := ln.Accept()
		conn.Write([]byte("ACK"))
		conn.Close()
	}
}
