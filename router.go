package main

import "strings"

type HandlerFunc func(*Request) *Response

type Router struct {
	routes map[string]HandlerFunc
}

func NewRouter() *Router {
	return &Router{
		routes: make(map[string]HandlerFunc),
	}
}
func (r *Router) Handle(method, path string, handler HandlerFunc) {
	key := method + " " + path
	r.routes[key] = handler

}

func (r *Router) Serve(req *Request) *Response {
	key := req.Method + " " + req.Path
	handler, ok := r.routes[key]

	if !ok {
		for methodPath := range r.routes {
			result := strings.SplitN(methodPath, " ", 2)
			if req.Path == result[1] {
				resp := methodNotAllowedHandler(req)
				return resp
			}
		}

		return &Response{
			StatusCode: 404,
			StatusText: "Not Found",
			Headers: map[string]string{
				"Content-Type": "text/plain",
			},
			Body: "404 Not Found",
		}
	}

	resp := handler(req)

	return resp
}
