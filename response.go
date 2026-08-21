package main

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

type Response struct {
	StatusCode int
	StatusText string
	Headers    map[string]string
	Body       string
}

func (resp *Response) MarshalHTTP() []byte {
	statusLine := fmt.Sprintf(
		"HTTP/1.1 %d %s\r\n",
		resp.StatusCode,
		resp.StatusText,
	)

	resp.Headers["Content-Length"] = strconv.Itoa(len(resp.Body))
	var builder strings.Builder
	for key, value := range resp.Headers {
		builder.WriteString(key)
		builder.WriteString(": ")
		builder.WriteString(value)
		builder.WriteString("\r\n")
	}
	builder.WriteString("\r\n")
	headers := builder.String()

	body := resp.Body 

	httpResponse := []byte(statusLine + headers + body)
	return httpResponse
}

func writeResponse(conn net.Conn, resp *Response) error {
	httpResponse := resp.MarshalHTTP()

	err := conn.SetWriteDeadline(time.Now().Add(30 * time.Second))
	if err != nil {
		return err
	}
	_, er := conn.Write(httpResponse)
	if er != nil {
		fmt.Println("error sending http response...")
	}
	return nil
}
