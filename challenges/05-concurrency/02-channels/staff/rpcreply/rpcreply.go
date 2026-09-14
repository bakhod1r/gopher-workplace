// Package rpcreply — Gopher Workplace challenge.
package rpcreply

// Request is one unit of work handed to the server, carrying the channel its
// reply must be sent on.
type Request struct {
	Key   string
	Reply chan Response
}

// Response is the server's answer.
type Response struct {
	Key   string
	Value string
}

// NewRequest builds a request for key, including the channel the caller will
// wait on. A caller that gives up waiting must never strand the server.
//
// Examples:
//
//	r := NewRequest("k"); r.Key => "k"
func NewRequest(key string) Request {
	// CHANGE CODE BELOW THIS LINE
	return Request{Key: key, Reply: make(chan Response)}
	// CHANGE CODE ABOVE THIS LINE
}

// Serve handles requests until in is closed, answering each on its own reply
// channel. The server must never be held up by a caller that has stopped
// waiting — it answers and moves straight on to the next request.
//
// Examples:
//
//	Serve(in, lookup) => each request is answered on its Reply channel
func Serve(in <-chan Request, lookup func(string) string) int {
	served := 0
	for req := range in {
		req.Reply <- Response{Key: req.Key, Value: lookup(req.Key)}
		served++
	}
	return served
}

// Call sends a request and waits for its reply, giving up if cancel fires
// first. Giving up must not cost anything: the server still answers, and that
// answer goes nowhere.
//
// Examples:
//
//	Call(in, "k", nil)   => the response, true
//	cancel already closed => Response{}, false
func Call(in chan<- Request, key string, cancel <-chan struct{}) (Response, bool) {
	req := NewRequest(key)

	select {
	case in <- req:
	case <-cancel:
		return Response{}, false
	}

	select {
	case resp := <-req.Reply:
		return resp, true
	case <-cancel:
		return Response{}, false
	}
}
