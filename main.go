package main

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func handleConnection(conn net.Conn, router *Router) {
	// defer func() {
	// 	fmt.Println("Goroutines:", runtime.NumGoroutine())
	// }()
	defer conn.Close()

	tempBuf := make([]byte, 1024)
	var requestBuffer []byte

	for {

		err := conn.SetReadDeadline(time.Now().Add(100 * time.Second))
		if err != nil {
			fmt.Println("Failed to set read deadline:", err)
			return
		}
		n, err := conn.Read(tempBuf)
		if err != nil {
			if err == io.EOF {
				return
			}
			netErr, ok := err.(net.Error)
			if ok && netErr.Timeout() {
				fmt.Println("Client timed out.")
				return
			}

			fmt.Println("Error reading from connection:", err)
			return
		}
		requestBuffer = append(requestBuffer, tempBuf[:n]...)
		if !bytes.Contains(requestBuffer, []byte("\r\n\r\n")) {
			// Headers are incomplete, keep reading
			continue
		}

		for {

			headerEnd := bytes.Index(requestBuffer, []byte("\r\n\r\n"))
			bodyStart := headerEnd + 4

			headers := requestBuffer[:headerEnd]
			headerText := string(headers)
			lines := strings.Split(headerText, "\r\n")
			contentLength := 0

			for _, line := range lines {

				headerParts := strings.SplitN(line, ":", 2)
				if len(headerParts) != 2 {
					continue
				}
				if headerParts[0] == "Content-Length" {
					n, err := strconv.Atoi(strings.TrimSpace(headerParts[1]))
					if err != nil {
						fmt.Println("Invalid Content-Length")
						return
					}

					contentLength = n
					break
				}
			}

			currentBodyLength := len(requestBuffer[bodyStart:])

			if currentBodyLength < contentLength {
				break // Need another Read()
			}

			requestEnd := bodyStart + contentLength
			rawRequest := string(requestBuffer[:requestEnd])
			requestBuffer = requestBuffer[requestEnd:]
			req, err := parseRequest(rawRequest)
			if err != nil {
				fmt.Println(err)
			} else {
				resp := router.Serve(req) // CONNECT TO ROUTER
				err := writeResponse(conn, resp)

				if err != nil {
					fmt.Println("Failed to write response:", err)
					return

				}

				if req.Headers["Connection"] == "close" {
					conn.Close() // u might not need this becasue u have it at the top on defer
					return
				}

			}
			if !bytes.Contains(requestBuffer, []byte("\r\n\r\n")) {
				break
			}

		}

	}
}

func main() {
	router := NewRouter()
	router.Handle("GET", "/hello", helloHandler)
	router.Handle("POST", "/login", loginHandler)

	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	} else {
		fmt.Println("Server is listening on port 8080")
		fmt.Println("Goroutines:", runtime.NumGoroutine())
	}

	//SERVER STATRED LISTENING (looping)
	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Println(err)
			continue
		} else {
			// fmt.Println("Accepted connection from", conn.RemoteAddr())
		}
		go handleConnection(conn, router)
		// fmt.Println("Goroutines:", runtime.NumGoroutine())
	}
}
