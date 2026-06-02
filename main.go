package main

import (
	"bufio"
	"log"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("Failed to start TCP server: %v", err)
	}

	defer listener.Close()
	log.Printf("HTTP server running on http://localhost:8080")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}

		log.Printf("Handling connection from %v...", conn.RemoteAddr())

		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)

	line, err := reader.ReadString('\n')
	if err != nil {
		log.Printf("Failed to read string: %v", err)
		return
	}

	log.Printf("Reading string: %v", line)

	body := "<html><h1>Hello from Go</h1></html>"

	response := "HTTP/1.1 200 OK\r\n" +
			"Content-Type: text/html\r\n" +
			"\r\n" +
			body

	_, err = conn.Write([]byte(response))

	if err != nil {
		log.Printf("Failed to write string: %v", err)
	}
}
