# Go HTTP Server

A low-level HTTP/1.1 server built from scratch in Go using TCP sockets and a goroutine-per-connection concurrency model.

This project was built to understand the fundamentals of HTTP networking without relying on Go's `net/http` server implementation. The server handles the network connection, HTTP request parsing, routing, request bodies, and response generation directly.

---

## Architecture

The server follows a goroutine-per-connection model.

```
                        ┌──────────────────┐
                        │   TCP Listener   │
                        └────────┬─────────┘
                                 │
                             Accept()
                                 │
            ┌─────────────────────┼─────────────────────┐
            │                     │                     │
            ▼                     ▼                     ▼
      Connection 1          Connection 2          Connection N
            │                     │                     │
            ▼                     ▼                     ▼
      Goroutine 1           Goroutine 2           Goroutine N
            │                     │                     │
            ▼                     ▼                     ▼
      Read Request          Read Request          Read Request
            │                     │                     │
            ▼                     ▼                     ▼
      HTTP Parser           HTTP Parser           HTTP Parser
            │                     │                     │
            ▼                     ▼                     ▼
        Router                Router                Router
            │                     │                     │
            ▼                     ▼                     ▼
      HTTP Response         HTTP Response         HTTP Response
```

Each accepted TCP connection is handled independently by its own goroutine. This allows one connection to block on network I/O without blocking the handling of other connections.

### HTTP Processing Pipeline

A request flows through the server approximately as:

```
TCP connection
      │
      ▼
  Read bytes
      │
      ▼
HTTP request parser
      │
      ▼
    Request
      │
      ▼
    Router
      │
      ▼
    Handler
      │
      ▼
 HTTP response
      │
      ▼
 Write response
```

The HTTP parser operates on the TCP byte stream rather than assuming that one network read corresponds to one complete HTTP request.

---
## Running the Server

Clone the repository and start the server with:

```bash
go run .
The server starts listening for HTTP connections on its configured address.

You can then send requests to it using a tool such as curl.

```
For example:

curl http://localhost:8080/hello
---

## HTTP Support

The server supports:

- HTTP/1.1 request parsing
- `GET`
- `POST`
- request bodies using `Content-Length`
- HTTP method parsing
- request-target parsing
- headers
- routing
- handler functions
- HTTP response generation
- multiple concurrent connections

The parser and router were implemented directly rather than using Go's `net/http` server.

---

## Concurrency Model

The server uses a goroutine-per-connection model:

```
Client 1 ──► Goroutine 1
Client 2 ──► Goroutine 2
Client 3 ──► Goroutine 3
Client N ──► Goroutine N
```

The Go runtime manages goroutine scheduling and the underlying network polling required for blocked network operations.

This model provides a straightforward programming model because each connection can be handled sequentially inside its goroutine.

---

## Testing

The server was tested at multiple layers.

### HTTP Parser

Parser tests cover valid requests as well as malformed and edge-case input.

### Server Behavior

The server was tested using real HTTP clients to verify request parsing, routing, request bodies, and responses.

### Load Testing

The server was load-tested using `wrk` under concurrent connections. The results from this server are also used as the baseline for the later `epoll-http-server` comparison.

---

## Relationship to Epoll Server

This project is the baseline implementation for my event-driven HTTP server:

**[epoll-http-server](https://github.com/Lesnam675/epoll-http-server)**

The baseline uses:

```
goroutine-per-connection
```

while the epoll implementation uses:

```
Linux epoll
    +
non-blocking sockets
    +
event-driven event loop
```

The two implementations were intentionally kept as separate repositories so they can be built, run, and benchmarked independently. The epoll project uses this server as the baseline for a controlled performance comparison.

---

## Benchmark Comparison

The corresponding epoll implementation was benchmarked against this server under increasing concurrent connection counts.

The comparison measured:

- throughput
- average latency
- p99 latency
- observed request timeouts
- behavior as concurrency increased

The complete benchmark report is maintained in the epoll server repository:

**[→ View the Epoll vs. Goroutine Benchmark](https://github.com/Lesnam675/epoll-http-server)**

---

## Technologies

- Go
- TCP
- HTTP/1.1
- Linux
- Goroutines
- `wrk`

---

## Status

**Completed**

This server serves as the goroutine-per-connection baseline for the subsequent event-driven `epoll` implementation and performance comparison.
