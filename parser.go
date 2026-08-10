package main

import "fmt"
import "strings"

type Request struct {
	Method  string
	Path    string
	Version string
	Headers map[string]string
	Body    string
}

func printRequest(req *Request) {
	fmt.Println("Method:", req.Method)
	fmt.Println("Path:", req.Path)
	fmt.Println("Version:", req.Version)
	fmt.Println("Headers:")
	for key, value := range req.Headers {
		fmt.Printf("  %s: %s\n", key, value)
	}
	fmt.Println(req.Body)
}

func parseRequest(data string) (*Request, error) {
	lines := strings.Split(data, "\r\n")
	if len(lines) == 0 {
		return nil, fmt.Errorf("invalid request format")
	}

	// Parse request line
	requestLine := strings.Fields(lines[0])
	if len(requestLine) != 3 {
		return nil, fmt.Errorf("invalid request line")
	}

	req := &Request{
		Method:  requestLine[0],
		Path:    requestLine[1],
		Version: requestLine[2],
		Headers: make(map[string]string),
	}

	// Parse headers.....
	i := 1
	for ; i < len(lines); i++ {
		if lines[i] == "" {
			i++ // Move to the first line of the body
			break
		}

		parts := strings.SplitN(lines[i], ":", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid header: %s", lines[i])
		}

		req.Headers[parts[0]] = strings.TrimSpace(parts[1])
	}

	// Parse body (everything after the blank line)
	if i < len(lines) {
		req.Body = strings.Join(lines[i:], "\r\n")
	}

	return req, nil
}
