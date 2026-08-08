package main

func helloHandler(req *Request) *Response {
	return &Response{
		StatusCode: 200,
		StatusText: "OK",
		Headers: map[string]string{
			"Content-Type": "text/plain",
		},
		Body: "Hello",
	}
}

func loginHandler(req *Request) *Response {
	return &Response{
		StatusCode: 200,
		StatusText: "OK",
		Headers: map[string]string{
			"Content-Type": "text/plain",
		},
		Body: "login...",
	}
}

func methodNotAllowedHandler(req *Request) *Response {
	return &Response{
		StatusCode: 405,
		StatusText: "Method Not Allowed",
		Headers: map[string]string{
			"Content-Type": "text/plain",
			"Allow":        "GET",
		},
		Body: "chnage the method thismethod not allowed but path exists",
	}
}
