package main

import (
	"io"
	"log"
	"net"
)

func main() {
	// 1. Ask the OS to open a listening socket
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("Kernel refused to bind port: %v", err)
	}
	defer listener.Close()
	log.Println("L4 Proxy listening on :8080...")

	for {
		// 2. Block and wait for a client's TCP handshake to complete
		clientConn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}

		// 3. Spawn a lightweight thread (Goroutine) for this specific client
		go handleConnection(clientConn)
	}
}

func handleConnection(clientConn net.Conn) {
	// CRITICAL: Prevent File Descriptor leaks
	defer clientConn.Close()

	// 4. Act as a client ourselves and dial the backend server
	// We are using tcpbin.com (a public echo server) for testing.
	backendConn, err := net.Dial("tcp", "tcpbin.com:4242")
	if err != nil {
		log.Printf("Failed to connect to backend: %v", err)
		return
	}
	defer backendConn.Close()

	// 5. Synchronize the bidirectional data stream
	done := make(chan struct{})

	// Stream: Client -> Backend
	go func() {
		io.Copy(backendConn, clientConn)
		done <- struct{}{}
	}()

	// Stream: Backend -> Client
	go func() {
		io.Copy(clientConn, backendConn)
		done <- struct{}{}
	}()

	// 6. Keep the function alive until one side hangs up
	<-done
	log.Println("Connection cleanly terminated.")
}
