// socket/socket.go
package socket

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

// Server đại diện cho một TCP socket server
type Server struct {
	Addr string
}

// NewServer tạo một server mới với địa chỉ bind cụ thể (vd: ":8080")
func NewServer(addr string) *Server {
	return &Server{Addr: addr}
}

// Start bắt đầu lắng nghe kết nối và xử lý các client
func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return err
	}
	defer ln.Close()

	fmt.Println("Server is listening on", s.Addr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}

		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()
	addr := conn.RemoteAddr().String()
	fmt.Println("New connection from", addr)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		msg := scanner.Text()
		fmt.Printf("Received from %s: %s\n", addr, msg)

		// Ví dụ: echo lại tin nhắn cho client
		response := strings.ToUpper(msg) + "\n"
		_, err := conn.Write([]byte(response))
		if err != nil {
			fmt.Println("Error writing to client:", err)
			return
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Connection error:", err)
	}

	fmt.Println("Connection closed from", addr)
}
